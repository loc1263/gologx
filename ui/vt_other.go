//go:build !windows

// Configuración de consola en sistemas distintos de Windows (no requiere habilitar secuencias VT).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package ui

import "os"

func enableVT(*os.File) {}

// Configure prepara la consola; en este sistema no hace falta.
func Configure() {}
