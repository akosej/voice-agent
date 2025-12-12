package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/akosej/voice-agent/internal/audio"
	"github.com/akosej/voice-agent/internal/commands"
	"github.com/akosej/voice-agent/internal/speech"
)

const (
	// Ruta al modelo de Vosk (descargar de https://alphacephei.com/vosk/models)
	// Para español: vosk-model-small-es-0.42 (~39MB)
	ModelPath = "./model"
)

func main() {
	fmt.Println("🤖 Agente de Reconocimiento de Voz - 100% Local")
	fmt.Println("================================================")
	fmt.Println()

	// Verificar que existe el modelo
	if _, err := os.Stat(ModelPath); os.IsNotExist(err) {
		log.Fatalf("❌ No se encontró el modelo en '%s'.\n"+
			"Descarga un modelo de: https://alphacephei.com/vosk/models\n"+
			"Para español: vosk-model-small-es-0.42\n"+
			"Extráelo y renombra la carpeta a 'model'", ModelPath)
	}

	// Crear contexto con cancelación
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Manejar señales de interrupción
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// 1. Inicializar captura de audio
	audioCapture, err := audio.NewAudioCapture()
	if err != nil {
		log.Fatalf("❌ Error inicializando captura de audio: %v", err)
	}
	defer audioCapture.Stop()

	// 2. Inicializar reconocedor Vosk
	recognizer, err := speech.NewVoskRecognizer(ModelPath, audio.SampleRate)
	if err != nil {
		log.Fatalf("❌ Error inicializando reconocedor Vosk: %v", err)
	}
	defer recognizer.Close()

	// 3. Inicializar procesador de comandos
	cmdProcessor := commands.NewCommandProcessor()

	// Mostrar comandos disponibles
	cmdProcessor.ListCommands()

	// 4. Iniciar captura de audio
	if err := audioCapture.Start(); err != nil {
		log.Fatalf("❌ Error iniciando captura de audio: %v", err)
	}

	fmt.Println("🎙️  Habla ahora... (Ctrl+C para salir)")
	fmt.Println()

	// 5. Pipeline de procesamiento
	go func() {
		audioChan := audioCapture.GetAudioChannel()
		textChan := recognizer.GetTextChannel()

		// Goroutine para procesar audio
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case audioData := <-audioChan:
					recognizer.ProcessAudio(audioData)
				}
			}
		}()

		// Goroutine para procesar texto reconocido
		for {
			select {
			case <-ctx.Done():
				return
			case text := <-textChan:
				cmdProcessor.ProcessText(text)
			}
		}
	}()

	// Esperar señal de interrupción
	<-sigChan
	fmt.Println("\n\n👋 Cerrando agente de voz...")
	cancel()
}
