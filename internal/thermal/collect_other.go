//go:build !windows

package thermal

import "errors"
func Collect()([]Reading,bool,error){return nil,false,errors.New("Windows ACPI thermal provider required")}
