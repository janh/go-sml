// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package sml

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math"

	"3e8.eu/go/sml/meter"
	"3e8.eu/go/sml/types"
)

// ExtractMeterData extracts meter readings from SML messages. If no readings are found, for example
// because there is no SML_GetList.Res message, it returns empty data. An error is only returned for
// severe inconsistencies in the message content, such as unexpected value types or units.
func ExtractMeterData(messages []types.SML_Message) (meter.Data, error) {
	var data meter.Data
	data.Values = make(map[meter.Type]meter.Value)

	for _, msg := range messages {
		if body, ok := msg.MessageBody.Val.(types.SML_GetList_Res); ok {
			for _, item := range body.ValList {
				if len(item.ObjName) != 6 {
					continue
				}
				if item.ObjName[0] != 1 || item.ObjName[1] != 0 || item.ObjName[5] != 255 {
					continue
				}

				var err error

				obis := fmt.Sprintf("%d.%d.%d", item.ObjName[2], item.ObjName[3], item.ObjName[4])

				switch obis {

				case "1.8.0":
					err = addEnergyValue(&data, item, meter.TypeEnergyInTotal)
				case "1.8.1":
					err = addEnergyValue(&data, item, meter.TypeEnergyInTariff1)
				case "1.8.2":
					err = addEnergyValue(&data, item, meter.TypeEnergyInTariff2)
				case "1.8.3":
					err = addEnergyValue(&data, item, meter.TypeEnergyInTariff3)
				case "1.8.4":
					err = addEnergyValue(&data, item, meter.TypeEnergyInTariff4)

				case "2.8.0":
					err = addEnergyValue(&data, item, meter.TypeEnergyOutTotal)
				case "2.8.1":
					err = addEnergyValue(&data, item, meter.TypeEnergyOutTariff1)
				case "2.8.2":
					err = addEnergyValue(&data, item, meter.TypeEnergyOutTariff2)
				case "2.8.3":
					err = addEnergyValue(&data, item, meter.TypeEnergyOutTariff3)
				case "2.8.4":
					err = addEnergyValue(&data, item, meter.TypeEnergyOutTariff4)

				case "15.7.0":
					err = addPowerValue(&data, item, meter.TypePowerAbsolute)

				case "16.7.0":
					err = addPowerValue(&data, item, meter.TypePowerTotal)
				case "36.7.0":
					err = addPowerValue(&data, item, meter.TypePowerPhase1)
				case "56.7.0":
					err = addPowerValue(&data, item, meter.TypePowerPhase2)
				case "76.7.0":
					err = addPowerValue(&data, item, meter.TypePowerPhase3)

				case "1.7.0", "1.7.255":
					err = addPowerValue(&data, item, meter.TypePowerInTotal)
				case "21.7.0", "21.7.255":
					err = addPowerValue(&data, item, meter.TypePowerInPhase1)
				case "41.7.0", "41.7.255":
					err = addPowerValue(&data, item, meter.TypePowerInPhase2)
				case "61.7.0", "61.7.255":
					err = addPowerValue(&data, item, meter.TypePowerInPhase3)

				case "2.7.0":
					err = addPowerValue(&data, item, meter.TypePowerOutTotal)
				case "22.7.0":
					err = addPowerValue(&data, item, meter.TypePowerOutPhase1)
				case "42.7.0":
					err = addPowerValue(&data, item, meter.TypePowerOutPhase2)
				case "62.7.0":
					err = addPowerValue(&data, item, meter.TypePowerOutPhase3)

				case "31.7.0":
					err = addCurrentValue(&data, item, meter.TypeCurrentPhase1)
				case "51.7.0":
					err = addCurrentValue(&data, item, meter.TypeCurrentPhase2)
				case "71.7.0":
					err = addCurrentValue(&data, item, meter.TypeCurrentPhase3)

				case "32.7.0":
					err = addVoltageValue(&data, item, meter.TypeVoltagePhase1)
				case "52.7.0":
					err = addVoltageValue(&data, item, meter.TypeVoltagePhase2)
				case "72.7.0":
					err = addVoltageValue(&data, item, meter.TypeVoltagePhase3)

				case "14.7.0":
					err = addFrequencyValue(&data, item, meter.TypeFrequency)

				default:
					continue
				}

				if err != nil {
					return meter.Data{}, err
				}
			}
		}
	}

	return data, nil
}

func addEnergyValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type) error {
	return addValue(d, entry, valueType, meter.UnitKiloWattHours, types.UnitWattHours, 0.001)
}

func addPowerValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type) error {
	return addValue(d, entry, valueType, meter.UnitWatts, types.UnitWatts, 1)
}

func addCurrentValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type) error {
	return addValue(d, entry, valueType, meter.UnitAmperes, types.UnitAmperes, 1)
}

func addVoltageValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type) error {
	return addValue(d, entry, valueType, meter.UnitVolts, types.UnitVolts, 1)
}

func addFrequencyValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type) error {
	return addValue(d, entry, valueType, meter.UnitHertz, types.UnitHertz, 1)
}

func addValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type,
	valueUnit meter.Unit, expectedUnit types.SML_Unit, factor float64) error {

	var value meter.Value

	if !entry.Unit.Valid || entry.Unit.Val != expectedUnit {
		return fmt.Errorf("unexpected unit %d for value with object name %s, expected %d",
			entry.Unit.Val, hex.EncodeToString(entry.ObjName), expectedUnit)
	}

	val, err := getScaledValue(entry)
	if err != nil {
		return fmt.Errorf("failed get value for object name %s: %w",
			hex.EncodeToString(entry.ObjName), err)
	}

	value.Val = val
	if factor != 1 {
		value.Val *= factor
	}

	value.Unit = valueUnit

	d.Values[valueType] = value

	return nil
}

func getScaledValue(entry types.SML_ListEntry) (float64, error) {
	var val float64

	switch x := entry.Value.Val.(type) {
	case types.Integer8:
		val = float64(x)
	case types.Integer16:
		val = float64(x)
	case types.Integer32:
		val = float64(x)
	case types.Integer64:
		val = float64(x)
	case types.Unsigned8:
		val = float64(x)
	case types.Unsigned16:
		val = float64(x)
	case types.Unsigned32:
		val = float64(x)
	case types.Unsigned64:
		val = float64(x)
	default:
		return 0, errors.New("value has incompatible type")
	}

	if entry.Scaler.Valid {
		val *= math.Pow10(int(entry.Scaler.Val))
	}

	return val, nil
}
