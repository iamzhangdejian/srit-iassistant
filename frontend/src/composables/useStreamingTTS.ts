import { ref, onUnmounted } from 'vue';

export type TTSState = 'idle' | 'connecting' | 'playing' | 'paused' | 'ended' | 'error';

export interface StreamingTTSOptions {
  modelId?: string; // TTS model ID; empty = backend auto-detects first TTS model
  voice?: string;
  speed?: number;
  onEnded?: () => void;
  onError?: (error: Error) => void;
}

interface TTSChunkEvent {
  index: number;
  total: number;
  audio: string; // base64-encoded audio bytes
  format: string;
  duration?: number;
}

interface TTSDoneEvent {
  total_duration: number;
  total_chunks: number;
}

interface TTSErrorEvent {
  error: string;
  index?: number;
  recover?: boolean;
}

/**
 * useStreamingTTS provides streaming text-to-speech synthesis.
 *
 * It connects to the backend SSE endpoint, buffers incoming audio chunks,
 * and plays them in order using the Web Audio API.
 */
export function useStreamingTTS() {
  const state = ref<TTSState>('idle');
  const progress = ref(0); // 0-100
  const totalDuration = ref(0);

  let audioContext: AudioContext | null = null;
  const sourceNodes: AudioBufferSourceNode[] = [];
  const bufferQueue: AudioBuffer[] = [];
  let currentIndex = 0;
  let totalChunks = 0;
  let isPlaying = false;
  let abortController: AbortController | null = null;

  const getAudioContext = (): AudioContext => {
    if (!audioContext || audioContext.state === 'closed') {
      audioContext = new AudioContext();
    }
    return audioContext;
  };

  const playNext = () => {
    if (bufferQueue.length === 0) {
      isPlaying = false;
      if (currentIndex >= totalChunks) {
        state.value = 'ended';
      }
      return;
    }

    if (!isPlaying) return;

    const buffer = bufferQueue.shift()!;
    const ctx = getAudioContext();
    const source = ctx.createBufferSource();
    source.buffer = buffer;
    source.connect(ctx.destination);
    source.onended = () => {
      currentIndex++;
      playNext();
    };
    source.start();
    sourceNodes.push(source);
  };

  const synthesize = async (text: string, options?: StreamingTTSOptions) => {
    // Stop any ongoing synthesis.
    stop();

    state.value = 'connecting';
    progress.value = 0;
    currentIndex = 0;
    totalChunks = 0;
    isPlaying = true;

    abortController = new AbortController();

    try {
      const response = await fetch('/api/v1/sessions/synthesize-stream', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          text,
          model_id: options?.modelId,
          voice: options?.voice,
          speed: options?.speed,
        }),
        signal: abortController.signal,
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`TTS request failed: ${response.status} ${errorText}`);
      }

      const reader = response.body?.getReader();
      if (!reader) {
        throw new Error('Response body is not readable');
      }

      const decoder = new TextDecoder();
      let buffer = '';

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;

        buffer += decoder.decode(value, { stream: true });

        // Parse SSE events.
        const lines = buffer.split('\n');
        buffer = lines.pop() || ''; // Keep incomplete line in buffer.

        for (const line of lines) {
          if (line.startsWith('event: chunk')) {
            // Next line should be data.
            continue;
          }
          if (line.startsWith('data: ')) {
            const dataStr = line.slice(6);
            try {
              const data = JSON.parse(dataStr);
              if ('index' in data) {
                // Chunk event.
                const chunk = data as TTSChunkEvent;
                totalChunks = chunk.total;

                if (chunk.audio) {
                  const audioBytes = Uint8Array.from(atob(chunk.audio), c => c.charCodeAt(0));
                  const ctx = getAudioContext();
                  const audioBuffer = await ctx.decodeAudioData(audioBytes.buffer.slice(0));
                  bufferQueue.push(audioBuffer);
                  progress.value = ((currentIndex + 1) / totalChunks) * 100;

                  // If this is the first chunk, start playing.
                  if (currentIndex === 0 && isPlaying) {
                    playNext();
                  }
                }
              } else if ('total_duration' in data) {
                // Done event.
                const done = data as TTSDoneEvent;
                totalDuration.value = done.total_duration;
              } else if ('error' in data) {
                // Error event.
                const err = data as TTSErrorEvent;
                console.warn(`TTS chunk ${err.index} failed: ${err.error}`);
              }
            } catch (e) {
              // Ignore parse errors for non-JSON data lines.
            }
          }
        }
      }

      // Stream ended.
      if (state.value === 'connecting') {
        state.value = 'ended';
      }
    } catch (err) {
      if ((err as Error).name === 'AbortError') {
        // Aborted by stop().
        state.value = 'idle';
      } else {
        state.value = 'error';
        options?.onError?.(err as Error);
      }
    }
  };

  const pause = () => {
    if (audioContext && audioContext.state === 'running') {
      audioContext.suspend();
      state.value = 'paused';
    }
  };

  const resume = () => {
    if (audioContext && audioContext.state === 'suspended') {
      audioContext.resume();
      state.value = 'playing';
    }
  };

  const stop = () => {
    isPlaying = false;
    sourceNodes.forEach(s => {
      try { s.stop(); } catch { /* ignore */ }
    });
    sourceNodes.length = 0;
    bufferQueue.length = 0;
    if (audioContext && audioContext.state !== 'closed') {
      audioContext.close();
    }
    audioContext = null;
    if (abortController) {
      abortController.abort();
      abortController = null;
    }
    state.value = 'idle';
    progress.value = 0;
  };

  onUnmounted(() => {
    stop();
  });

  return { state, progress, totalDuration, synthesize, pause, resume, stop };
}
