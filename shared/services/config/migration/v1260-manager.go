package migration

// upgradeFromV1260 migrates configs created between v1.18.9 and v1.26.0, where
// new installs still received the pre-v1.18.9 gas defaults ("2" and "150").
// Both values must match the old defaults so an explicit override of either
// setting is preserved.
func upgradeFromV1260(serializedConfig map[string]map[string]string) error {
	smartnode, exists := serializedConfig["smartnode"]
	if !exists {
		return nil
	}

	if smartnode["priorityFee"] == "2" && smartnode["minipoolStakeGasThreshold"] == "150" {
		smartnode["priorityFee"] = "0.01"
		smartnode["minipoolStakeGasThreshold"] = "20"
	}
	return nil
}
