//go:build !windows

package main
import "errors"
func collectStorageHealth()(StorageHealthSnapshot,error){return StorageHealthSnapshot{},errors.New("Windows storage provider required")}
