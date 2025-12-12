package main

// VERSIÓN SIMPLIFICADA - Sin dependencias de C
// Esta versión usa solo bibliotecas Go puras

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Simulador simple de reconocimiento de voz
// En producción, integrar con una API local de Vosk a través de HTTP

type SimpleVoiceAgent struct {
	commands map[string]func() error
}

func NewSimpleVoiceAgent() *SimpleVoiceAgent {
	agent := &SimpleVoiceAgent{
		commands: make(map[string]func() error),
	}
	agent.registerCommands()
	return agent
}

func (a *SimpleVoiceAgent) registerCommands() {
	// Comandos básicos
	a.commands["navegador"] = openBrowser
	a.commands["calculadora"] = openCalculator
	a.commands["notepad"] = openNotepad
	a.commands["salir"] = func() error {
		fmt.Println("👋 Adiós!")
		os.Exit(0)
		return nil
	}
}

func (a *SimpleVoiceAgent) ProcessCommand(text string) {
	text = strings.ToLower(strings.TrimSpace(text))

	for keyword, action := range a.commands {
		if strings.Contains(text, keyword) {
			fmt.Printf("✨ Ejecutando: %s\n", keyword)
			if err := action(); err != nil {
				log.Printf("❌ Error: %v\n", err)
			}
			return
		}
	}

	fmt.Printf("⚠️  Comando no reconocido: %s\n", text)
}

func (a *SimpleVoiceAgent) ListCommands() {
	fmt.Println("\n📋 Comandos disponibles:")
	for cmd := range a.commands {
		fmt.Printf("  • %s\n", cmd)
	}
	fmt.Println()
}

// Funciones de comandos

func openBrowser() error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "https://www.google.com")
	case "darwin":
		cmd = exec.Command("open", "https://www.google.com")
	default:
		cmd = exec.Command("xdg-open", "https://www.google.com")
	}
	return cmd.Start()
}

func openCalculator() error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("calc.exe")
	case "darwin":
		cmd = exec.Command("open", "-a", "Calculator")
	default:
		cmd = exec.Command("gnome-calculator")
	}
	return cmd.Start()
}

func openNotepad() error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("notepad.exe")
	case "darwin":
		cmd = exec.Command("open", "-a", "TextEdit")
	default:
		cmd = exec.Command("gedit")
	}
	return cmd.Start()
}

func main() {
	fmt.Println("🤖 Agente de Comandos de Voz (Versión Simplificada)")
	fmt.Println("===================================================")
	fmt.Println()
	fmt.Println("⚠️  NOTA: Esta es una versión de texto para pruebas.")
	fmt.Println("Para reconocimiento de voz real, instala dependencias CGO.")
	fmt.Println()

	agent := NewSimpleVoiceAgent()
	agent.ListCommands()

	fmt.Println("💬 Escribe comandos (o 'salir' para terminar):")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		text := scanner.Text()
		if text == "" {
			continue
		}

		agent.ProcessCommand(text)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
