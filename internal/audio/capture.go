package audio

import (
	"fmt"
	"log"

	"github.com/gordonklaus/portaudio"
)

const (
	SampleRate      = 16000 // 16kHz requerido por Vosk
	FramesPerBuffer = 1024
	Channels        = 1 // Mono
)

// AudioCapture maneja la captura de audio desde el micrófono
type AudioCapture struct {
	stream *portaudio.Stream
	buffer []int16
	output chan []int16
}

// NewAudioCapture crea una nueva instancia de captura de audio
func NewAudioCapture() (*AudioCapture, error) {
	err := portaudio.Initialize()
	if err != nil {
		return nil, fmt.Errorf("error inicializando PortAudio: %w", err)
	}

	ac := &AudioCapture{
		buffer: make([]int16, FramesPerBuffer),
		output: make(chan []int16, 100),
	}

	return ac, nil
}

// Start inicia la captura de audio del micrófono
func (ac *AudioCapture) Start() error {
	var err error
	ac.stream, err = portaudio.OpenDefaultStream(
		Channels, // input channels
		0,        // output channels
		float64(SampleRate),
		FramesPerBuffer,
		ac.buffer,
	)
	if err != nil {
		return fmt.Errorf("error abriendo stream de audio: %w", err)
	}

	err = ac.stream.Start()
	if err != nil {
		return fmt.Errorf("error iniciando stream: %w", err)
	}

	log.Println("🎤 Captura de audio iniciada...")

	// Goroutine para capturar audio continuamente
	go func() {
		for {
			err := ac.stream.Read()
			if err != nil {
				log.Printf("Error leyendo audio: %v", err)
				continue
			}

			// Copiar buffer y enviarlo al canal
			audioCopy := make([]int16, len(ac.buffer))
			copy(audioCopy, ac.buffer)

			select {
			case ac.output <- audioCopy:
			default:
				// Si el canal está lleno, descartamos el frame más antiguo
			}
		}
	}()

	return nil
}

// GetAudioChannel retorna el canal de salida de audio
func (ac *AudioCapture) GetAudioChannel() <-chan []int16 {
	return ac.output
}

// Stop detiene la captura de audio
func (ac *AudioCapture) Stop() error {
	if ac.stream != nil {
		err := ac.stream.Stop()
		if err != nil {
			return err
		}
		err = ac.stream.Close()
		if err != nil {
			return err
		}
	}
	portaudio.Terminate()
	close(ac.output)
	log.Println("🔇 Captura de audio detenida")
	return nil
}
