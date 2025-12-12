package speech

import (
	"encoding/json"
	"fmt"
	"log"
	"unsafe"

	vosk "github.com/alphacep/vosk-api/go"
)

// VoskRecognizer maneja el reconocimiento de voz usando Vosk
type VoskRecognizer struct {
	model      *vosk.VoskModel
	recognizer *vosk.VoskRecognizer
	textOutput chan string
}

// VoskResult estructura del JSON que retorna Vosk
type VoskResult struct {
	Text string `json:"text"`
}

// NewVoskRecognizer crea un nuevo reconocedor de Vosk
func NewVoskRecognizer(modelPath string, sampleRate float64) (*VoskRecognizer, error) {
	// Cargar modelo de Vosk (debe estar descargado localmente)
	model, err := vosk.NewModel(modelPath)
	if err != nil {
		return nil, fmt.Errorf("error cargando modelo Vosk: %w", err)
	}

	// Crear reconocedor
	rec, err := vosk.NewRecognizer(model, sampleRate)
	if err != nil {
		return nil, fmt.Errorf("error creando reconocedor: %w", err)
	}

	// Habilitar palabras individuales en el resultado
	rec.SetWords(1)

	vr := &VoskRecognizer{
		model:      model,
		recognizer: rec,
		textOutput: make(chan string, 10),
	}

	log.Println("✅ Modelo Vosk cargado correctamente")
	return vr, nil
}

// ProcessAudio procesa el audio y extrae el texto
func (vr *VoskRecognizer) ProcessAudio(audioData []int16) {
	// Convertir []int16 a []byte para Vosk
	byteData := int16ToBytes(audioData)

	// Enviar datos de audio al reconocedor
	state := vr.recognizer.AcceptWaveform(byteData)

	if state > 0 {
		// Resultado final (cuando el usuario termina de hablar)
		result := vr.recognizer.Result()
		text := vr.extractText(result)
		if text != "" {
			log.Printf("🗣️  Reconocido: \"%s\"", text)
			vr.textOutput <- text
		}
	} else {
		// Resultado parcial (mientras el usuario está hablando)
		partial := vr.recognizer.PartialResult()
		text := vr.extractText(partial)
		if text != "" {
			log.Printf("💬 Parcial: \"%s\"", text)
		}
	}
}

// GetTextChannel retorna el canal de texto reconocido
func (vr *VoskRecognizer) GetTextChannel() <-chan string {
	return vr.textOutput
}

// extractText extrae el campo "text" del JSON de Vosk
func (vr *VoskRecognizer) extractText(jsonStr string) string {
	var result VoskResult
	err := json.Unmarshal([]byte(jsonStr), &result)
	if err != nil {
		return ""
	}
	return result.Text
}

// Close libera recursos del reconocedor
func (vr *VoskRecognizer) Close() {
	if vr.recognizer != nil {
		vr.recognizer.Free()
	}
	if vr.model != nil {
		vr.model.Free()
	}
	close(vr.textOutput)
	log.Println("🔒 Reconocedor Vosk cerrado")
}

// int16ToBytes convierte un slice de int16 a bytes
func int16ToBytes(input []int16) []byte {
	if len(input) == 0 {
		return nil
	}

	// Convertir usando unsafe para mejor rendimiento
	byteSlice := make([]byte, len(input)*2)
	for i, val := range input {
		byteSlice[i*2] = byte(val)
		byteSlice[i*2+1] = byte(val >> 8)
	}

	return byteSlice
}

// Alternative usando unsafe (más rápido pero menos seguro)
func int16ToBytesUnsafe(input []int16) []byte {
	return (*(*[]byte)(unsafe.Pointer(&input)))[:len(input)*2]
}
