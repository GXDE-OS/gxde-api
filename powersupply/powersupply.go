/*
 * Copyright (C) 2016 ~ 2018 Deepin Technology Co., Ltd.
 *
 * Author:     jouyouyun <jouyouwen717@gmail.com>
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>.
 */

package powersupply

import (
	"errors"
	"fmt"
	"strings"

	"pkg.deepin.io/dde/api/powersupply/battery"
	"pkg.deepin.io/gir/gudev-1.0"
)

const subsystemPowerSupply = "power_supply"

var errClientIsNil = errors.New("gudev.Client is nil")

func isSystemPowerSupply(dev *gudev.Device) bool {
	scope := dev.GetSysfsAttr("scope")
	switch {
	case strings.EqualFold(scope, "device"):
		return false
	case strings.EqualFold(scope, "system"):
		return true
	default:
		return true
	}
}

func IsBattery(dev *gudev.Device) bool {
	attrType := dev.GetSysfsAttr("type")
	subsystem := dev.GetSubsystem()
	return subsystem == subsystemPowerSupply && strings.EqualFold(attrType, "battery")
}

func IsSystemBattery(dev *gudev.Device) bool {
	return IsBattery(dev) && isSystemPowerSupply(dev)
}

func IsMains(dev *gudev.Device) bool {
	subsystem := dev.GetSubsystem()
	attrType := dev.GetSysfsAttr("type")
	return subsystem == subsystemPowerSupply && strings.EqualFold(attrType, "mains")
}

// IsSystemLinePower reports whether dev is a possible source of system power.
// Unlike IsMains, it includes USB inputs and excludes peripheral supplies.
func IsSystemLinePower(dev *gudev.Device) bool {
	return dev.GetSubsystem() == subsystemPowerSupply &&
		isLinePower(dev.GetSysfsAttr("type"), dev.GetSysfsAttr("scope"), dev.HasSysfsAttr("online"))
}

func isLinePower(kind, scope string, hasOnline bool) bool {
	switch strings.ToLower(kind) {
	case "mains":
		// Legacy adapters often lack scope. A missing online reading on a
		// known adapter must still be reported as an error by ACOnline.
		return !strings.EqualFold(scope, "device")
	case "usb", "usb_dcp", "usb_cdp", "usb_aca", "usb_c", "usb_pd", "usb_pd_drp", "brickid":
		return hasOnline && strings.EqualFold(scope, "system")
	}
	return false
}

func GetDevices(client *gudev.Client) []*gudev.Device {
	return client.QueryBySubsystem(subsystemPowerSupply)
}

func getClient() *gudev.Client {
	return gudev.NewClient([]string{subsystemPowerSupply})
}

// ACOnline reports whether a system power input exists and whether any is online.
func ACOnline() (bool, bool, error) {
	client := getClient()
	if client == nil {
		return false, false, errClientIsNil
	}
	defer client.Unref()
	devices := GetDevices(client)
	defer func() {
		for _, dev := range devices {
			dev.Unref()
		}
	}()
	return ACOnlineFromDevices(devices)
}

// ACOnlineFromDevices checks a freshly enumerated snapshot. The caller retains
// ownership of the devices. An online input is conclusive even if other inputs
// could not be read. Otherwise an error means the online state is unknown.
func ACOnlineFromDevices(devices []*gudev.Device) (exists, online bool, err error) {
	var readings []string
	for _, dev := range devices {
		if IsSystemLinePower(dev) {
			readings = append(readings, dev.GetSysfsAttr("online"))
		}
	}
	return aggregateOnline(readings)
}

func aggregateOnline(readings []string) (exists, online bool, err error) {
	for _, value := range readings {
		switch value {
		case "0":
		case "1", "2": // Linux uses 2 for programmable supplies (USB PD PPS).
			return true, true, nil
		default:
			err = fmt.Errorf("invalid power supply online value %q", value)
		}
	}
	return len(readings) != 0, false, err
}

func GetSystemBatteryInfos() ([]*battery.BatteryInfo, error) {
	client := getClient()
	if client == nil {
		return nil, errClientIsNil
	}
	defer client.Unref()
	devices := GetDevices(client)
	defer func() {
		for _, dev := range devices {
			dev.Unref()
		}
	}()

	var ret []*battery.BatteryInfo
	for _, bat := range devices {
		if !IsSystemBattery(bat) {
			continue
		}
		batInfo := battery.GetBatteryInfo(bat)
		ret = append(ret, batInfo)
	}
	return ret, nil
}
