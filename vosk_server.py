#!/usr/bin/env python3
"""
Servidor HTTP simple para Vosk
Compatible con el cliente Go
"""
from aiohttp import web
import json
from vosk import Model, KaldiRecognizer

# Configuración
MODEL_PATH = "model/vosk-model-small-es-0.42"
SAMPLE_RATE = 16000
PORT = 2700

# Cargar modelo
print(f"🔄 Cargando modelo desde {MODEL_PATH}...")
model = Model(MODEL_PATH)
print("✅ Modelo cargado correctamente")

async def recognize_audio(request):
    """Maneja petición HTTP POST con audio"""
    try:
        # Leer datos de audio del cuerpo de la petición
        audio_data = await request.read()
        
        if not audio_data:
            return web.json_response({"error": "No audio data"}, status=400)
        
        print(f"📥 Recibido audio: {len(audio_data)} bytes")
        
        # Crear reconocedor
        rec = KaldiRecognizer(model, SAMPLE_RATE)
        rec.SetWords(True)
        
        # Procesar audio (skip WAV header si existe - primeros 44 bytes)
        if audio_data.startswith(b'RIFF'):
            audio_data = audio_data[44:]  # Skip WAV header
        
        # Procesar audio en chunks
        chunk_size = 4000
        for i in range(0, len(audio_data), chunk_size):
            chunk = audio_data[i:i + chunk_size]
            rec.AcceptWaveform(chunk)
        
        # Obtener resultado final
        result = json.loads(rec.FinalResult())
        text = result.get("text", "")
        
        print(f"✅ Transcripción: '{text}'")
        
        return web.json_response({"text": text})
        
    except Exception as e:
        print(f"❌ Error: {e}")
        return web.json_response({"error": str(e)}, status=500)

async def health_check(request):
    """Endpoint para verificar estado del servidor"""
    return web.json_response({"status": "ok", "model": MODEL_PATH})

async def root_get(request):
    """Responde a GET en raíz para verificación"""
    return web.Response(text="Vosk Server OK", status=200)

def main():
    """Inicia el servidor HTTP"""
    app = web.Application()
    app.router.add_post('/', recognize_audio)
    app.router.add_get('/', root_get)
    app.router.add_get('/health', health_check)
    
    print(f"🚀 Iniciando servidor Vosk HTTP en puerto {PORT}...")
    print(f"📡 Esperando peticiones en http://localhost:{PORT}")
    
    web.run_app(app, host='localhost', port=PORT)

if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        print("\n👋 Servidor detenido")
