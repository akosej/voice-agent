package main

// VERSIÓN CON VOSK-SERVER
// Usa vosk-server (servicio HTTP local) en vez de bindings directos
// No requiere CGO ni dependencias de C en Go

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const (
	VoskServerURL = "http://localhost:2700" // Vosk-server local
)

type VoskResponse struct {
	Text string `json:"text"`
}

type VoiceAgentHTTP struct {
	commands   map[string]func() error
	voskServer string
}

func NewVoiceAgentHTTP() *VoiceAgentHTTP {
	agent := &VoiceAgentHTTP{
		commands:   make(map[string]func() error),
		voskServer: VoskServerURL,
	}
	agent.registerCommands()
	return agent
}

func (a *VoiceAgentHTTP) registerCommands() {
	a.commands["navegador"] = openBrowser
	a.commands["calculadora"] = openCalculator
	a.commands["notepad"] = openNotepad
	a.commands["salir"] = func() error {
		fmt.Println("👋 Adiós!")
		os.Exit(0)
		return nil
	}
}

func (a *VoiceAgentHTTP) RecognizeFromFile(audioFile string) (string, error) {
	// Leer archivo de audio
	data, err := os.ReadFile(audioFile)
	if err != nil {
		return "", fmt.Errorf("error leyendo archivo: %w", err)
	}

	// Enviar a vosk-server
	resp, err := http.Post(a.voskServer, "audio/x-raw", bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("error conectando con vosk-server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("error del servidor: %d", resp.StatusCode)
	}

	// Parsear respuesta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result VoskResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	return result.Text, nil
}

func (a *VoiceAgentHTTP) ProcessCommand(text string) {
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

func (a *VoiceAgentHTTP) CheckVoskServer() bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(a.voskServer)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (a *VoiceAgentHTTP) ListCommands() {
	fmt.Println("\n📋 Comandos disponibles:")
	for cmd := range a.commands {
		fmt.Printf("  • %s\n", cmd)
	}
	fmt.Println()
}

// Funciones helper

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
	fmt.Println("🤖 Agente de Voz con Vosk-Server")
	fmt.Println("=================================")
	fmt.Println()

	agent := NewVoiceAgentHTTP()

	// Verificar si vosk-server está corriendo
	fmt.Println("🔍 Verificando vosk-server...")
	if !agent.CheckVoskServer() {
		fmt.Printf("⚠️  Vosk-server no está corriendo en %s\n", VoskServerURL)
		fmt.Println()
		fmt.Println("📋 Para iniciar vosk-server:")
		fmt.Println("   1. Instalar: pip install vosk websockets")
		fmt.Println("   2. Descargar modelo: https://alphacephei.com/vosk/models")
		fmt.Println("   3. Ejecutar: python -m vosk.server --model-path model/ --port 2700")
		fmt.Println()
		fmt.Println("🔄 Continuando en modo texto...")
		fmt.Println()
	} else {
		fmt.Println("✅ Vosk-server conectado")
	}

	agent.ListCommands()

	fmt.Println("💬 Escribe comandos (o 'salir' para terminar):")
	fmt.Println("   Para audio: proporciona la ruta del archivo .wav")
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

		// Si es una ruta de archivo, reconocerlo
		if strings.HasSuffix(text, ".wav") && fileExists(text) {
			fmt.Println("🎤 Reconociendo audio...")
			recognized, err := agent.RecognizeFromFile(text)
			if err != nil {
				log.Printf("❌ Error: %v\n", err)
				continue
			}
			fmt.Printf("🗣️  Reconocido: \"%s\"\n", recognized)
			text = recognized
		}

		agent.ProcessCommand(text)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
