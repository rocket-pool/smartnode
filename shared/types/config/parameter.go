package config

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// A parameter that can be configured by the user
type Parameter struct {
	ID                    string             `yaml:"id,omitempty"`
	Name                  string             `yaml:"name,omitempty"`
	Description           string             `yaml:"description,omitempty"`
	Type                  ParameterType      `yaml:"type,omitempty"`
	Default               map[Network]any    `yaml:"default,omitempty"`
	MaxLength             int                `yaml:"maxLength,omitempty"`
	DecimalPlaces         int32              `yaml:"decimalPlaces,omitempty"` // For ParameterType_Decimal: the maximum number of decimal places a value may have
	Regex                 string             `yaml:"regex,omitempty"`
	Advanced              bool               `yaml:"advanced,omitempty"`
	AffectsContainers     []ContainerID      `yaml:"affectsContainers,omitempty"`
	CanBeBlank            bool               `yaml:"canBeBlank,omitempty"`
	OverwriteOnUpgrade    bool               `yaml:"overwriteOnUpgrade,omitempty"`
	Sensitive             bool               `yaml:"sensitive,omitempty"`
	SkipUserSettings      bool               `yaml:"-"`
	Options               []ParameterOption  `yaml:"options,omitempty"`
	Value                 any                `yaml:"-"`
	DescriptionsByNetwork map[Network]string `yaml:"-"`
}

// A single option in a choice parameter
type ParameterOption struct {
	Name        string `yaml:"name,omitempty"`
	Description string `yaml:"description,omitempty"`
	Value       any    `yaml:"value,omitempty"`
}

// Apply a network change to a parameter
func (param *Parameter) ChangeNetwork(oldNetwork Network, newNetwork Network) {

	// Get the current value and the defaults per-network
	currentValue := param.Value
	oldDefault, exists := param.Default[oldNetwork]
	if !exists {
		oldDefault = param.Default[Network_All]
	}
	newDefault, exists := param.Default[newNetwork]
	if !exists {
		newDefault = param.Default[Network_All]
	}

	// If the old value matches the old default, replace it with the new default
	if valuesEqual(currentValue, oldDefault) {
		param.Value = newDefault
	}

	// Update the description, if applicable
	param.UpdateDescription(newNetwork)
}

// Serializes the parameter's value into a string
func (param *Parameter) Serialize(serializedParams map[string]string) {
	if param.Sensitive || param.SkipUserSettings {
		return
	}

	var value string
	if param.Value == nil {
		value = ""
	} else {
		value = fmt.Sprint(param.Value)
	}

	serializedParams[param.ID] = value
}

// Deserializes a map of settings into this parameter
func (param *Parameter) Deserialize(serializedParams map[string]string, network Network) error {
	// Update the description, if applicable
	param.UpdateDescription(network)

	if param.Sensitive || param.SkipUserSettings {
		return param.SetToDefault(network)
	}

	value, exists := serializedParams[param.ID]
	if !exists {
		return param.SetToDefault(network)
	}

	var err error
	switch param.Type {
	case ParameterType_Int:
		param.Value, err = strconv.ParseInt(value, 0, 0)
	case ParameterType_Uint:
		param.Value, err = strconv.ParseUint(value, 0, 0)
	case ParameterType_Uint16:
		var result uint64
		result, err = strconv.ParseUint(value, 0, 16)
		param.Value = uint16(result)
	case ParameterType_Bool:
		param.Value, err = strconv.ParseBool(value)
	case ParameterType_String:
		if param.Regex != "" {
			regex := regexp.MustCompile(param.Regex)
			if param.Value != "" && !regex.MatchString(value) {
				return fmt.Errorf("cannot deserialize parameter [%s]: value [%s] did not match the expected format", param.ID, value)
			}
		}
		if param.MaxLength > 0 {
			if len(value) > param.MaxLength {
				return fmt.Errorf("cannot deserialize parameter [%s]: value [%s] is longer than the max length of [%d]", param.ID, value, param.MaxLength)
			}
		}
		if !param.CanBeBlank && value == "" {
			return param.SetToDefault(network)
		}
		param.Value = value
	case ParameterType_Choice:
		// The more complicated one since Go doesn't have generics
		// Get the value of the first option, get its type, and convert the value to that
		if len(param.Options) < 1 {
			err = fmt.Errorf("this parameter is marked as a choice but does not have any options")
		} else {
			valueType := reflect.TypeFor[string]()
			paramType := reflect.TypeOf(param.Options[0].Value)
			if !valueType.ConvertibleTo(paramType) {
				err = fmt.Errorf("value type %s cannot be converted to parameter type %s", valueType.Name(), paramType.Name())
			} else {
				param.Value = reflect.ValueOf(value).Convert(paramType).Interface()
			}
		}
	case ParameterType_Decimal:
		// Values saved by older versions were floats and may carry binary noise
		// (e.g. 0.30000000000000004), so round to the supported precision on load
		// rather than refusing to load the config. User input is checked strictly
		// by ParseDecimal.
		var d decimal.Decimal
		d, err = decimal.NewFromString(strings.TrimSpace(value))
		if err == nil && d.IsNegative() {
			err = errors.New("value must not be negative")
		}
		param.Value = d.Round(param.DecimalPlaces)
	}

	if err != nil {
		return fmt.Errorf("cannot deserialize parameter [%s]: %w", param.ID, err)
	}

	return nil
}

// Set the value to the default for the provided config's network
func (param *Parameter) SetToDefault(network Network) error {
	defaultSetting, err := param.GetDefault(network)
	if err != nil {
		return err
	}
	param.Value = defaultSetting
	return nil
}

// Get the default value for the provided network
func (param *Parameter) GetDefault(network Network) (any, error) {
	defaultSetting, exists := param.Default[network]
	if !exists {
		defaultSetting, exists = param.Default[Network_All]
		if !exists {
			return nil, fmt.Errorf("%s doesn't have a default for network %s or all networks", param.ID, network)
		}
	}

	return defaultSetting, nil
}

// Set the network-specific description of the parameter
func (param *Parameter) UpdateDescription(network Network) {
	if param.DescriptionsByNetwork != nil {
		newDesc, exists := param.DescriptionsByNetwork[network]
		if exists {
			param.Description = newDesc
		}
	}
}

// Get the Value of the Parameter as a string.
// Required for fmt.Sprint (and therefore text/template) to print the parameter correctly.
func (param *Parameter) String() string {
	return fmt.Sprint(param.Value)
}

// ParseDecimal parses user input for a ParameterType_Decimal parameter. It
// rejects negative values and values with more than DecimalPlaces decimal places.
func (param *Parameter) ParseDecimal(value string) (decimal.Decimal, error) {
	d, err := decimal.NewFromString(strings.TrimSpace(value))
	if err != nil {
		return decimal.Zero, fmt.Errorf("[%s] is not a valid number", value)
	}
	if d.IsNegative() {
		return decimal.Zero, fmt.Errorf("[%s] must not be negative", value)
	}
	if !d.Equal(d.Truncate(param.DecimalPlaces)) {
		return decimal.Zero, fmt.Errorf("[%s] has too many decimal places (at most %d allowed)", value, param.DecimalPlaces)
	}
	return d, nil
}

// DecimalValue returns the value of a ParameterType_Decimal parameter.
// It panics if the parameter holds any other type of value.
func (param *Parameter) DecimalValue() decimal.Decimal {
	return param.Value.(decimal.Decimal)
}

// Compare two parameter values. decimal.Decimal holds a pointer, so it can't be compared with ==.
func valuesEqual(a, b any) bool {
	if da, ok := a.(decimal.Decimal); ok {
		db, ok := b.(decimal.Decimal)
		return ok && da.Equal(db)
	}
	return a == b
}
