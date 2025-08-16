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

				case "0.0.9", "96.1.0":
					err = addMeterID(&data, item)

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

				case "81.7.1":
					err = addPhaseAngleValue(&data, item, meter.TypePhaseAngleUL1ToUL2)
				case "81.7.2":
					err = addPhaseAngleValue(&data, item, meter.TypePhaseAngleUL1ToUL3)
				case "81.7.10":
					err = addPhaseAngleValue(&data, item, meter.TypePhaseAngleUL2ToUL1)
				case "81.7.12":
					err = addPhaseAngleValue(&data, item, meter.TypePhaseAngleUL2ToUL3)
				case "81.7.20":
					err = addPhaseAngleValue(&data, item, meter.TypePhaseAngleUL3ToUL1)
				case "81.7.21":
					err = addPhaseAngleValue(&data, item, meter.TypePhaseAngleUL3ToUL2)

				case "81.7.4":
					err = addPhaseAngleValue(&data, item, meter.TypePhaseAngleUL1ToIL1)
				case "81.7.15":
					err = addPhaseAngleValue(&data, item, meter.TypePhaseAngleUL2ToIL2)
				case "81.7.26":
					err = addPhaseAngleValue(&data, item, meter.TypePhaseAngleUL3ToIL3)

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

	addDerivedValues(&data)

	return data, nil
}

func addMeterID(d *meter.Data, entry types.SML_ListEntry) error {
	octetString, ok := entry.Value.Val.(types.OctetString)
	if !ok {
		return errors.New("meter ID value has incompatible type")
	}

	d.MeterID = []byte(octetString)

	return nil
}

func addEnergyValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type) error {
	return addValue(d, entry, valueType, meter.UnitKiloWattHours, types.UnitWattHours, -3)
}

func addPowerValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type) error {
	return addValue(d, entry, valueType, meter.UnitWatts, types.UnitWatts, 0)
}

func addCurrentValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type) error {
	return addValue(d, entry, valueType, meter.UnitAmperes, types.UnitAmperes, 0)
}

func addVoltageValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type) error {
	return addValue(d, entry, valueType, meter.UnitVolts, types.UnitVolts, 0)
}

func addPhaseAngleValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type) error {
	return addValue(d, entry, valueType, meter.UnitDegrees, types.UnitDegrees, 0)
}

func addFrequencyValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type) error {
	return addValue(d, entry, valueType, meter.UnitHertz, types.UnitHertz, 0)
}

func addValue(d *meter.Data, entry types.SML_ListEntry, valueType meter.Type,
	valueUnit meter.Unit, expectedUnit types.SML_Unit, addScaler int8) error {

	var value meter.Value

	if !entry.Unit.Valid || entry.Unit.Val != expectedUnit {
		return fmt.Errorf("unexpected unit %d for value with object name %s, expected %d",
			entry.Unit.Val, hex.EncodeToString(entry.ObjName), expectedUnit)
	}

	val, scaler, err := getValue(entry)
	if err != nil {
		return fmt.Errorf("failed get value for object name %s: %w",
			hex.EncodeToString(entry.ObjName), err)
	}

	value.Val = val
	value.Scaler = scaler + addScaler

	value.Unit = valueUnit

	d.Values[valueType] = value

	return nil
}

func getValue(entry types.SML_ListEntry) (val int64, scaler int8, err error) {
	switch x := entry.Value.Val.(type) {
	case types.Integer8:
		val = int64(x)
	case types.Integer16:
		val = int64(x)
	case types.Integer32:
		val = int64(x)
	case types.Integer64:
		val = int64(x)
	case types.Unsigned8:
		val = int64(x)
	case types.Unsigned16:
		val = int64(x)
	case types.Unsigned32:
		val = int64(x)
	case types.Unsigned64:
		val = int64(x)
	default:
		err = errors.New("value has incompatible type")
		return
	}

	if entry.Scaler.Valid {
		scaler = int8(entry.Scaler.Val)
	}

	return
}

func addDerivedValues(d *meter.Data) {
	addSumIfNotExists(d, meter.TypeEnergyInTotal, []meter.Type{
		meter.TypeEnergyInTariff1,
		meter.TypeEnergyInTariff2,
		meter.TypeEnergyInTariff3,
		meter.TypeEnergyInTariff4,
	})

	addSumIfNotExists(d, meter.TypeEnergyOutTotal, []meter.Type{
		meter.TypeEnergyOutTariff1,
		meter.TypeEnergyOutTariff2,
		meter.TypeEnergyOutTariff3,
		meter.TypeEnergyOutTariff4,
	})

	addSumIfNotExists(d, meter.TypePowerInTotal, []meter.Type{
		meter.TypePowerInPhase1,
		meter.TypePowerInPhase2,
		meter.TypePowerInPhase3,
	})

	addSumIfNotExists(d, meter.TypePowerOutTotal, []meter.Type{
		meter.TypePowerOutPhase1,
		meter.TypePowerOutPhase2,
		meter.TypePowerOutPhase3,
	})

	addInOutIfNotExists(d, meter.TypePowerTotal, meter.TypePowerInTotal, meter.TypePowerOutTotal)
	addInOutIfNotExists(d, meter.TypePowerPhase1, meter.TypePowerInPhase1, meter.TypePowerOutPhase1)
	addInOutIfNotExists(d, meter.TypePowerPhase2, meter.TypePowerInPhase2, meter.TypePowerOutPhase2)
	addInOutIfNotExists(d, meter.TypePowerPhase3, meter.TypePowerInPhase3, meter.TypePowerOutPhase3)

	addPowerIfNotExists(d, meter.TypePowerPhase1,
		meter.TypeVoltagePhase1, meter.TypeCurrentPhase1, meter.TypePhaseAngleUL1ToIL1)
	addPowerIfNotExists(d, meter.TypePowerPhase2,
		meter.TypeVoltagePhase2, meter.TypeCurrentPhase2, meter.TypePhaseAngleUL2ToIL2)
	addPowerIfNotExists(d, meter.TypePowerPhase3,
		meter.TypeVoltagePhase3, meter.TypeCurrentPhase3, meter.TypePhaseAngleUL3ToIL3)

	addSumIfNotExists(d, meter.TypePowerTotal, []meter.Type{
		meter.TypePowerPhase1,
		meter.TypePowerPhase2,
		meter.TypePowerPhase3,
	})

	addReverseAngleIfNotExists(d, meter.TypePhaseAngleUL1ToUL2, meter.TypePhaseAngleUL2ToUL1)
	addReverseAngleIfNotExists(d, meter.TypePhaseAngleUL2ToUL3, meter.TypePhaseAngleUL3ToUL2)
	addReverseAngleIfNotExists(d, meter.TypePhaseAngleUL3ToUL1, meter.TypePhaseAngleUL1ToUL3)

	addAnglesIfNotExists(d, meter.TypePhaseAngleUL1ToUL2, meter.TypePhaseAngleUL2ToUL1,
		meter.TypePhaseAngleUL2ToUL3, meter.TypePhaseAngleUL3ToUL1)
	addAnglesIfNotExists(d, meter.TypePhaseAngleUL2ToUL3, meter.TypePhaseAngleUL3ToUL2,
		meter.TypePhaseAngleUL3ToUL1, meter.TypePhaseAngleUL1ToUL2)
	addAnglesIfNotExists(d, meter.TypePhaseAngleUL3ToUL1, meter.TypePhaseAngleUL1ToUL3,
		meter.TypePhaseAngleUL1ToUL2, meter.TypePhaseAngleUL2ToUL3)
}

func addSumIfNotExists(d *meter.Data, sumType meter.Type, individualTypes []meter.Type) {
	if _, ok := d.Values[sumType]; ok {
		return
	}

	var valid bool
	var value meter.Value

	for _, t := range individualTypes {
		if item, ok := d.Values[t]; ok {
			if !valid {
				value = item
				valid = true
			} else {
				if item.Unit != value.Unit {
					return
				}
				normalizeScalers(&value, &item)
				value.Val += item.Val
			}
		}
	}

	if valid {
		value.Derived = true
		d.Values[sumType] = value
	}
}

func addInOutIfNotExists(d *meter.Data, inOutType, inType, outType meter.Type) {
	if _, ok := d.Values[inOutType]; ok {
		return
	}

	var valid bool
	var value meter.Value

	if itemIn, ok := d.Values[inType]; ok {
		if !valid {
			value.Unit = itemIn.Unit
			valid = true
		} else {
			if itemIn.Unit != value.Unit {
				return
			}
		}
		normalizeScalers(&value, &itemIn)
		value.Val += itemIn.Val
	}

	if itemOut, ok := d.Values[outType]; ok {
		if !valid {
			value.Unit = itemOut.Unit
			valid = true
		} else {
			if itemOut.Unit != value.Unit {
				return
			}
		}
		normalizeScalers(&value, &itemOut)
		value.Val -= itemOut.Val
	}

	if valid {
		value.Derived = true
		d.Values[inOutType] = value
	}
}

func addReverseAngleIfNotExists(d *meter.Data, angle1Type, angle2Type meter.Type) {
	itemAngle1, ok1 := d.Values[angle1Type]
	itemAngle2, ok2 := d.Values[angle2Type]

	if !ok1 && ok2 {
		addReverseAngle(d, angle1Type, itemAngle2)
	} else if !ok2 && ok1 {
		addReverseAngle(d, angle2Type, itemAngle1)
	}
}

func addReverseAngle(d *meter.Data, targetType meter.Type, srcItem meter.Value) {
	if srcItem.Unit != meter.UnitDegrees {
		return
	}

	factor := getScalerFractionFactor(srcItem.Scaler)
	if factor < 1 {
		return
	}

	d.Values[targetType] = meter.Value{
		Val:     (360*factor - srcItem.Val) % (360 * factor),
		Scaler:  srcItem.Scaler,
		Unit:    meter.UnitDegrees,
		Derived: true,
	}
}

func addAnglesIfNotExists(d *meter.Data, destType, reverseType, src1Type, src2Type meter.Type) {
	if _, ok := d.Values[destType]; ok {
		return
	}

	itemSrc1, ok := d.Values[src1Type]
	if !ok || itemSrc1.Unit != meter.UnitDegrees {
		return
	}

	itemSrc2, ok := d.Values[src2Type]
	if !ok || itemSrc2.Unit != meter.UnitDegrees {
		return
	}

	scaler := normalizeScalers(&itemSrc1, &itemSrc2)
	factor := getScalerFractionFactor(scaler)
	if factor < 1 {
		return
	}

	val := (720*factor - itemSrc1.Val - itemSrc2.Val) % (360 * factor)
	valReverse := (360*factor - val) % (360 * factor)

	d.Values[destType] = meter.Value{
		Val:     val,
		Scaler:  scaler,
		Unit:    meter.UnitDegrees,
		Derived: true,
	}

	d.Values[reverseType] = meter.Value{
		Val:     valReverse,
		Scaler:  scaler,
		Unit:    meter.UnitDegrees,
		Derived: true,
	}
}

func addPowerIfNotExists(d *meter.Data, powerType, voltageType, currentType, angleType meter.Type) {
	if _, ok := d.Values[powerType]; ok {
		return
	}

	itemVoltage, ok := d.Values[voltageType]
	if !ok || itemVoltage.Unit != meter.UnitVolts {
		return
	}

	itemCurrent, ok := d.Values[currentType]
	if !ok || itemCurrent.Unit != meter.UnitAmperes {
		return
	}

	itemAngle, ok := d.Values[angleType]
	if !ok || itemAngle.Unit != meter.UnitDegrees {
		return
	}

	val := itemVoltage.ValFloat64() * itemCurrent.ValFloat64() * math.Cos(itemAngle.ValFloat64()*math.Pi/180)

	value := meter.Value{
		Val:     int64(math.Round(val * 10)),
		Scaler:  -1,
		Unit:    meter.UnitWatts,
		Derived: true,
	}

	d.Values[powerType] = value
}

func normalizeScalers(itemA, itemB *meter.Value) int8 {
	for itemA.Scaler < itemB.Scaler {
		itemB.Scaler--
		itemB.Val *= 10
	}

	for itemB.Scaler < itemA.Scaler {
		itemA.Scaler--
		itemA.Val *= 10
	}

	return itemA.Scaler
}

func getScalerFractionFactor(scaler int8) int64 {
	if scaler > 0 {
		return -1
	}

	var factor int64 = 1
	for scaler < 0 {
		factor *= 10
		scaler++
	}

	return factor
}
