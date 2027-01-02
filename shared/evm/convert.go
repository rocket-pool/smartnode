package evm

import (
	"fmt"
	"math/big"
	"time"
)

// TryMap is like Map, for conversions that can fail
func TryMap[T, U any](call Call[T], convert func(T) (U, error)) Call[U] {
	return Call[U]{
		to:       call.to,
		method:   call.method,
		calldata: call.calldata,
		decode: func(data []byte) (U, error) {
			value, err := call.decode(data)
			if err != nil {
				var zero U
				return zero, err
			}
			return convert(value)
		},
	}
}

// ToUint converts an integer to a smaller unsigned type, if it fits
func ToUint[T ~uint8 | ~uint16 | ~uint32 | ~uint64](value *big.Int) (T, error) {
	if value.IsUint64() {
		if result := T(value.Uint64()); uint64(result) == value.Uint64() {
			return result, nil
		}
	}
	return 0, fmt.Errorf("%s doesn't fit in a %T", value, T(0))
}

// ToTime converts a Unix timestamp in seconds
func ToTime(value *big.Int) (time.Time, error) {
	if !value.IsInt64() {
		return time.Time{}, fmt.Errorf("%s is out of range for a timestamp", value)
	}
	return time.Unix(value.Int64(), 0), nil
}

// ToDuration converts a number of seconds
func ToDuration(value *big.Int) (time.Duration, error) {
	nanoseconds := new(big.Int).Mul(value, big.NewInt(int64(time.Second)))
	if !nanoseconds.IsInt64() {
		return 0, fmt.Errorf("%s seconds is out of range for a duration", value)
	}
	return time.Duration(nanoseconds.Int64()), nil
}

// CopyBytes copies dynamic bytes into a fixed size array. Empty bytes leave it zeroed, any other length has to match.
func CopyBytes(dst []byte, value []byte) error {
	if len(value) != 0 && len(value) != len(dst) {
		return fmt.Errorf("got %d bytes, want %d", len(value), len(dst))
	}
	copy(dst, value)
	return nil
}
