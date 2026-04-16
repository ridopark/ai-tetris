// Synthesized retro Tetris sounds using Web Audio API
//
// State is stored on `globalThis` so it survives Turbopack HMR / module
// re-evaluation during Next.js client-side navigation in dev mode.

interface AudioState {
  audioCtx: AudioContext | null;
  musicGain: GainNode | null;
  musicPlaying: boolean;
  musicTimeouts: number[];
}

const KEY = "__tetris_audio__";

function getState(): AudioState {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const g = globalThis as any;
  if (!g[KEY]) {
    g[KEY] = {
      audioCtx: null,
      musicGain: null,
      musicPlaying: false,
      musicTimeouts: [] as number[],
    };
  }
  return g[KEY] as AudioState;
}

function ctx(): AudioContext {
  const s = getState();
  if (!s.audioCtx || s.audioCtx.state === "closed") {
    s.audioCtx = new AudioContext();
  }
  if (s.audioCtx.state === "suspended") {
    s.audioCtx.resume();
  }
  return s.audioCtx;
}

// Call from any user gesture to ensure AudioContext is created & running.
// Must be called within a click / keydown / touchstart call stack so the
// browser's autoplay policy allows the context to enter "running" state.
export function initAudio() {
  ctx();
}

function playTone(freq: number, duration: number, type: OscillatorType = "square", volume = 0.15) {
  const c = ctx();
  if (c.state !== "running") return; // Don't queue on a suspended context
  const osc = c.createOscillator();
  const gain = c.createGain();
  osc.type = type;
  osc.frequency.value = freq;
  // Anchor the gain with setValueAtTime so the exponentialRamp has a
  // well-defined starting point (required by the Web Audio spec).
  gain.gain.setValueAtTime(volume, c.currentTime);
  gain.gain.exponentialRampToValueAtTime(0.001, c.currentTime + duration);
  osc.connect(gain);
  gain.connect(c.destination);
  osc.start(c.currentTime);
  osc.stop(c.currentTime + duration);
}

function playNoise(duration: number, volume = 0.1) {
  const c = ctx();
  if (c.state !== "running") return;
  const bufferSize = c.sampleRate * duration;
  const buffer = c.createBuffer(1, bufferSize, c.sampleRate);
  const data = buffer.getChannelData(0);
  for (let i = 0; i < bufferSize; i++) {
    data[i] = Math.random() * 2 - 1;
  }
  const source = c.createBufferSource();
  source.buffer = buffer;
  const gain = c.createGain();
  gain.gain.setValueAtTime(volume, c.currentTime);
  gain.gain.exponentialRampToValueAtTime(0.001, c.currentTime + duration);
  source.connect(gain);
  gain.connect(c.destination);
  source.start();
}

export function playSound(event: string) {
  try {
    switch (event) {
      case "move":
      case "left":
      case "right":
        playTone(200, 0.05, "square", 0.15);
        break;
      case "rotate":
      case "rotateCW":
      case "rotateCCW":
        playTone(400, 0.08, "square", 0.2);
        break;
      case "softDrop":
        playTone(150, 0.04, "square", 0.12);
        break;
      case "hardDrop":
        playTone(100, 0.15, "triangle", 0.3);
        playNoise(0.08, 0.2);
        break;
      case "lock":
        playTone(180, 0.1, "square", 0.2);
        break;
      case "hold":
        playTone(300, 0.06, "triangle", 0.2);
        setTimeout(() => playTone(450, 0.06, "triangle", 0.2), 40);
        break;
      case "lineClear":
        playTone(523, 0.1, "square", 0.3);
        setTimeout(() => playTone(659, 0.1, "square", 0.3), 50);
        setTimeout(() => playTone(784, 0.1, "square", 0.3), 100);
        setTimeout(() => playTone(1047, 0.15, "square", 0.25), 150);
        break;
      case "tetris":
        playTone(523, 0.12, "square", 0.35);
        setTimeout(() => playTone(659, 0.12, "square", 0.35), 60);
        setTimeout(() => playTone(784, 0.12, "square", 0.35), 120);
        setTimeout(() => playTone(1047, 0.12, "square", 0.35), 180);
        setTimeout(() => playTone(1319, 0.2, "square", 0.3), 240);
        break;
      case "garbage":
        playTone(80, 0.2, "sawtooth", 0.25);
        playNoise(0.15, 0.15);
        break;
      case "levelUp":
        [523, 587, 659, 784, 880, 1047].forEach((freq, i) => {
          setTimeout(() => playTone(freq, 0.12, "square", 0.25), i * 60);
        });
        break;
      case "gameOver":
        [400, 350, 300, 250].forEach((freq, i) => {
          setTimeout(() => playTone(freq, 0.3, "triangle", 0.3), i * 150);
        });
        break;
    }
  } catch {
    // Silently fail if audio isn't available
  }
}

// Korobeiniki melody
const MELODY: [number, number][] = [
  [659, 1], [494, 0.5], [523, 0.5], [587, 1], [523, 0.5], [494, 0.5],
  [440, 1], [440, 0.5], [523, 0.5], [659, 1], [587, 0.5], [523, 0.5],
  [494, 1], [494, 0.5], [523, 0.5], [587, 1], [659, 1],
  [523, 1], [440, 1], [440, 1], [0, 1],
  [587, 1], [587, 0.5], [698, 0.5], [880, 1], [784, 0.5], [698, 0.5],
  [659, 1], [659, 0.5], [523, 0.5], [659, 1], [587, 0.5], [523, 0.5],
  [494, 1], [494, 0.5], [523, 0.5], [587, 1], [659, 1],
  [523, 1], [440, 1], [440, 1], [0, 1],
];

const BASS: [number, number][] = [
  [165, 2], [131, 2], [147, 2], [131, 2],
  [165, 2], [131, 2], [147, 2], [131, 2],
  [165, 2], [131, 2], [147, 2], [131, 2],
  [165, 2], [131, 2], [147, 2], [131, 2],
];

export function startMusic(bpm = 140) {
  const s = getState();
  if (s.musicPlaying) return;

  const c = ctx();
  if (c.state !== "running") return; // Don't start music on a suspended context

  s.musicPlaying = true;
  s.musicGain = c.createGain();
  s.musicGain.gain.setValueAtTime(0.25, c.currentTime);
  s.musicGain.connect(c.destination);

  const beatDuration = 60 / bpm;

  function scheduleLoop() {
    const st = getState();
    if (!st.musicPlaying) return;

    let melodyTime = 0;
    for (const [freq, beats] of MELODY) {
      const duration = beats * beatDuration;
      if (freq > 0) {
        const t = melodyTime;
        const id = window.setTimeout(() => {
          const inner = getState();
          if (!inner.musicPlaying || !inner.musicGain) return;
          const ac = ctx();
          if (ac.state !== "running") return;
          const osc = ac.createOscillator();
          const gain = ac.createGain();
          osc.type = "square";
          osc.frequency.value = freq;
          gain.gain.setValueAtTime(0.18, ac.currentTime);
          gain.gain.exponentialRampToValueAtTime(0.001, ac.currentTime + duration * 0.9);
          osc.connect(gain);
          gain.connect(inner.musicGain!);
          osc.start();
          osc.stop(ac.currentTime + duration * 0.9);
        }, t * 1000);
        st.musicTimeouts.push(id);
      }
      melodyTime += duration;
    }

    let bassTime = 0;
    for (const [freq, beats] of BASS) {
      const duration = beats * beatDuration;
      if (freq > 0) {
        const t = bassTime;
        const id = window.setTimeout(() => {
          const inner = getState();
          if (!inner.musicPlaying || !inner.musicGain) return;
          const ac = ctx();
          if (ac.state !== "running") return;
          const osc = ac.createOscillator();
          const gain = ac.createGain();
          osc.type = "triangle";
          osc.frequency.value = freq;
          gain.gain.setValueAtTime(0.12, ac.currentTime);
          gain.gain.exponentialRampToValueAtTime(0.001, ac.currentTime + duration * 0.8);
          osc.connect(gain);
          gain.connect(inner.musicGain!);
          osc.start();
          osc.stop(ac.currentTime + duration * 0.8);
        }, t * 1000);
        st.musicTimeouts.push(id);
      }
      bassTime += duration;
    }

    const id = window.setTimeout(scheduleLoop, melodyTime * 1000);
    st.musicTimeouts.push(id);
  }

  scheduleLoop();
}

export function stopMusic() {
  const s = getState();
  s.musicPlaying = false;
  for (const id of s.musicTimeouts) {
    clearTimeout(id);
  }
  s.musicTimeouts = [];
  if (s.musicGain) {
    s.musicGain.gain.setValueAtTime(0, ctx().currentTime);
    s.musicGain = null;
  }
}
