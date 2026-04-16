"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { createAndStartGame } from "@/hooks/use-game-actions";
import { PIECE_COLORS } from "@/lib/constants";
import { initAudio } from "@/lib/audio";
import { Header } from "@/components/header";
import { Footer } from "@/components/footer";

const features = [
  {
    title: "Play vs AI",
    description: "Compete against a Claude-powered AI that adapts to your skill level",
    icon: "🤖",
    gradient: "from-[#31d2f7]/20 to-[#b451f7]/20",
  },
  {
    title: "Side by Side",
    description: "Watch both boards in real-time -- see every move the AI makes",
    icon: "⚔️",
    gradient: "from-[#f7931e]/20 to-[#f74b4b]/20",
  },
  {
    title: "Competitive",
    description: "Clear lines to send garbage to your opponent. Last one standing wins",
    icon: "💥",
    gradient: "from-[#51f74b]/20 to-[#31d2f7]/20",
  },
  {
    title: "Classic Rules",
    description: "SRS rotation, 7-bag randomizer, hold piece, ghost piece -- full guideline Tetris",
    icon: "🎮",
    gradient: "from-[#b451f7]/20 to-[#f7d631]/20",
  },
];

const steps = [
  { step: "1", title: "Hit Play", description: "No sign-up needed. Just click and go.", icon: "▶️" },
  { step: "2", title: "Stack & Clear", description: "Use keyboard or touch controls to play classic Tetris.", icon: "🧱" },
  { step: "3", title: "Beat the AI", description: "Clear more lines and send garbage to the AI to win.", icon: "🏆" },
];

const floatingPieces = ["I", "O", "T", "S", "Z", "J", "L"];

function FloatingBlock({ piece, delay, left, size }: { piece: string; delay: number; left: number; size: number }) {
  const colorMap: Record<string, string> = { I: PIECE_COLORS[1], O: PIECE_COLORS[2], T: PIECE_COLORS[3], S: PIECE_COLORS[4], Z: PIECE_COLORS[5], J: PIECE_COLORS[6], L: PIECE_COLORS[7] };
  return (
    <span
      className="absolute pointer-events-none select-none animate-float opacity-20"
      style={{
        left: `${left}%`,
        animationDelay: `${delay}s`,
        animationDuration: `${14 + delay}s`,
        top: "-40px",
        width: size,
        height: size,
        backgroundColor: colorMap[piece],
        borderRadius: "3px",
        boxShadow: `0 0 ${size}px ${colorMap[piece]}40`,
      }}
    />
  );
}

function HeroMockup() {
  const [tick, setTick] = useState(0);

  useEffect(() => {
    const interval = setInterval(() => setTick((t) => t + 1), 600);
    return () => clearInterval(interval);
  }, []);

  // Animated mini board
  const rows = 8;
  const cols = 6;
  const board = Array.from({ length: rows }, (_, r) =>
    Array.from({ length: cols }, (_, c) => {
      // Build up a pattern that changes with tick
      if (r >= rows - 2) return (c + tick) % 3 !== 0 ? ((c + r) % 7) + 1 : 0;
      if (r >= rows - 3 && c > 1 && c < 5) return tick % 4 === 0 ? 3 : 0;
      return 0;
    })
  );

  // Active piece
  const pieceIdx = tick % 7;
  const pieceCol = (tick * 2) % (cols - 1);
  const pieceRow = Math.min(tick % 4, rows - 4);

  return (
    <div className="relative mx-auto">
      <div
        className="rounded-xl border border-gray-800 p-2"
        style={{ background: "#0a0a14", boxShadow: "0 0 60px rgba(99,102,241,0.15), 0 20px 40px rgba(0,0,0,0.5)" }}
      >
        <div style={{ display: "grid", gridTemplateColumns: `repeat(${cols}, 18px)`, gridTemplateRows: `repeat(${rows}, 18px)`, gap: "2px" }}>
          {board.flatMap((row, r) =>
            row.map((cell, c) => {
              const isActive = r >= pieceRow && r < pieceRow + 2 && c >= pieceCol && c < pieceCol + 2;
              const color = isActive ? PIECE_COLORS[pieceIdx + 1] : cell > 0 ? PIECE_COLORS[cell] : "#0d0d18";
              return (
                <div
                  key={`${r}-${c}`}
                  style={{
                    backgroundColor: color,
                    borderRadius: "2px",
                    boxShadow: (isActive || cell > 0) ? `0 0 6px ${color}60` : "none",
                    transition: "background-color 0.3s",
                  }}
                />
              );
            })
          )}
        </div>
      </div>

      {/* Floating badges */}
      <div className="absolute -top-3 -right-6 sm:-right-10 bg-gray-900 border border-gray-800 rounded-lg px-3 py-1.5 text-xs animate-float-slow">
        <span>🤖 AI Opponent</span>
      </div>
      <div className="absolute -bottom-3 -left-6 sm:-left-10 bg-gray-900 border border-gray-800 rounded-lg px-3 py-1.5 text-xs animate-float-slow-reverse">
        <span>⚡ Real-time</span>
      </div>
    </div>
  );
}

function StatsBar() {
  return (
    <div className="grid grid-cols-3 gap-4 max-w-lg mx-auto mt-12 sm:mt-16">
      {[
        { value: "< 1s", label: "Input Latency" },
        { value: "7", label: "Tetrominoes" },
        { value: "LLM", label: "AI Brain" },
      ].map((stat) => (
        <div key={stat.label} className="text-center">
          <div className="text-xl sm:text-2xl font-bold tracking-tight text-white">{stat.value}</div>
          <div className="text-xs text-gray-500 mt-1">{stat.label}</div>
        </div>
      ))}
    </div>
  );
}

const DIFFICULTY_LABELS: Record<number, string> = {
  1: "Very Easy",
  3: "Easy",
  5: "Medium",
  7: "Hard",
  10: "Impossible",
};

export default function HomePage() {
  const router = useRouter();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [difficulty, setDifficulty] = useState(7);

  useEffect(() => {
    const apiUrl = process.env.NEXT_PUBLIC_API_URL || "";
    fetch(`${apiUrl}/api/visit`, { method: "POST" }).catch(() => {});
    // Unlock audio on any interaction with the landing page
    const unlock = () => initAudio();
    window.addEventListener("click", unlock);
    window.addEventListener("keydown", unlock);
    window.addEventListener("touchstart", unlock);
    return () => {
      window.removeEventListener("click", unlock);
      window.removeEventListener("keydown", unlock);
      window.removeEventListener("touchstart", unlock);
    };
  }, []);

  const handlePlay = async () => {
    initAudio();
    setLoading(true);
    setError("");
    try {
      const gameId = await createAndStartGame(difficulty);
      router.push(`/game?id=${gameId}`);
    } catch (e) {
      setLoading(false);
      const msg = e instanceof Error ? e.message : String(e);
      if (msg.includes("Failed to fetch") || msg.includes("NetworkError")) {
        setError("Could not connect to game server. Your network may be blocking the connection. Try: https://tetris-api.ridopark.com/healthz");
      } else {
        setError(`Could not start game: ${msg}`);
      }
      console.error("Game start failed:", e);
    }
  };

  return (
    <div className="bg-gray-950 text-white">
      <Header />

      {/* Hero Section */}
      <section className="relative overflow-hidden">
        <div className="absolute inset-0 overflow-hidden pointer-events-none">
          {floatingPieces.map((piece, i) => (
            <FloatingBlock key={i} piece={piece} delay={i * 2.5} left={5 + i * 13} size={14 + (i % 3) * 6} />
          ))}
        </div>

        <div className="mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8 py-16 sm:py-24">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-12 lg:gap-16 items-center">
            <div className="text-center lg:text-left">
              <div className="inline-flex items-center gap-2 rounded-full border border-gray-800 bg-gray-900/50 px-4 py-1.5 text-sm text-gray-400 mb-6">
                <span className="relative flex h-2 w-2">
                  <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-green-400 opacity-75"></span>
                  <span className="relative inline-flex rounded-full h-2 w-2 bg-green-500"></span>
                </span>
                Free to play -- no sign-up needed
              </div>

              <h1 className="text-4xl sm:text-5xl lg:text-[56px] font-bold leading-[1.1] tracking-[-1.5px]">
                Tetris, But You<br />
                <span className="bg-gradient-to-r from-cyan-400 via-purple-400 to-orange-400 bg-clip-text text-transparent">
                  Play Against AI
                </span>
              </h1>
              <p className="mt-6 text-lg text-gray-400 max-w-lg mx-auto lg:mx-0 leading-relaxed">
                Classic Tetris with a twist -- compete side by side against a
                Claude-powered AI opponent in real-time.
              </p>
              {/* Difficulty selector */}
              <div className="mt-8 max-w-xs mx-auto lg:mx-0">
                <div className="flex items-center justify-between text-sm mb-2">
                  <span className="text-gray-500">AI Difficulty</span>
                  <span className="text-white font-semibold">{DIFFICULTY_LABELS[difficulty] || `Level ${difficulty}`}</span>
                </div>
                <input
                  type="range"
                  min={1}
                  max={10}
                  value={difficulty}
                  onChange={(e) => setDifficulty(Number(e.target.value))}
                  className="w-full accent-indigo-500"
                />
                <div className="flex justify-between text-xs text-gray-600 mt-1">
                  <span>Easy</span>
                  <span>Hard</span>
                </div>
              </div>

              <div className="mt-6 flex flex-col sm:flex-row items-center gap-4 justify-center lg:justify-start">
                <button
                  onClick={handlePlay}
                  disabled={loading}
                  className="rounded-lg bg-indigo-600 px-8 py-3.5 text-base font-semibold hover:bg-indigo-500 active:bg-indigo-500 transition-all hover:scale-[1.02] hover:shadow-[0_0_20px_rgba(99,102,241,0.4)] disabled:opacity-50"
                >
                  {loading ? "Starting..." : "Play Now"}
                </button>
                <a
                  href="#how-it-works"
                  className="rounded-lg border border-gray-700 px-8 py-3.5 text-base text-gray-300 hover:bg-gray-900 transition-all"
                >
                  How It Works
                </a>
              </div>
              {error && (
                <p className="mt-4 text-sm text-red-400">{error}</p>
              )}

              <StatsBar />
            </div>

            <div className="flex justify-center lg:justify-end">
              <HeroMockup />
            </div>
          </div>
        </div>

        {/* Background glows */}
        <div className="absolute inset-0 -z-10 overflow-hidden">
          <div className="absolute -top-40 right-0 h-[500px] w-[500px] rounded-full bg-indigo-600/8 blur-[100px]" />
          <div className="absolute bottom-0 -left-20 h-[400px] w-[400px] rounded-full bg-cyan-500/8 blur-[100px]" />
          <div className="absolute top-1/3 left-1/2 h-[300px] w-[300px] rounded-full bg-purple-500/5 blur-[80px]" />
        </div>
      </section>

      {/* Trust strip */}
      <section className="border-y border-gray-800/50 py-5">
        <div className="mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8">
          <div className="flex flex-wrap items-center justify-center gap-4 sm:gap-6 text-sm text-gray-500">
            <span>🎮 Classic Tetris Rules</span>
            <span className="hidden sm:inline text-gray-800">|</span>
            <span>🤖 Powered by Claude Haiku</span>
            <span className="hidden sm:inline text-gray-800">|</span>
            <span>⚡ Real-time SSE Streaming</span>
            <span className="hidden sm:inline text-gray-800">|</span>
            <span>📱 Mobile Friendly</span>
          </div>
        </div>
      </section>

      {/* Features Section */}
      <section id="features" className="py-16 sm:py-24">
        <div className="mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8">
          <div className="text-center mb-12 sm:mb-16">
            <p className="text-sm text-gray-500 mb-3 uppercase tracking-wider">Features</p>
            <h2 className="text-3xl sm:text-[44px] font-bold leading-tight tracking-[-1.2px]">
              Not Your Ordinary Tetris
            </h2>
            <p className="mt-4 text-gray-400 max-w-xl mx-auto">
              Everything you love about Tetris, plus a competitive AI opponent
              that thinks before it drops.
            </p>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
            {features.map((f) => (
              <div
                key={f.title}
                className="group rounded-xl border border-gray-800/50 bg-gray-900/30 p-6 hover:border-gray-700 transition-all"
              >
                <div className={`h-24 -mx-6 -mt-6 mb-5 rounded-t-xl bg-gradient-to-br ${f.gradient} flex items-center justify-center`}>
                  <span className="text-4xl group-hover:scale-110 transition-transform duration-300">{f.icon}</span>
                </div>
                <h3 className="text-base font-semibold mb-1">{f.title}</h3>
                <p className="text-sm text-gray-500">{f.description}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* How It Works */}
      <section id="how-it-works" className="py-16 sm:py-24">
        <div className="mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8">
          <div className="text-center mb-12 sm:mb-16">
            <p className="text-sm text-gray-500 mb-3 uppercase tracking-wider">How It Works</p>
            <h2 className="text-3xl sm:text-[44px] font-bold leading-tight tracking-[-1.2px]">
              Three Steps. That&apos;s It.
            </h2>
          </div>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-8 relative">
            <div className="hidden md:block absolute top-14 left-[20%] right-[20%] h-px bg-gray-800" />
            {steps.map((item) => (
              <div key={item.step} className="text-center relative">
                <div className="inline-flex h-16 w-16 items-center justify-center rounded-2xl bg-gray-900 border border-gray-800 text-2xl mb-5 relative z-10">
                  {item.icon}
                </div>
                <div className="inline-block bg-indigo-600 text-white text-xs font-medium px-2.5 py-0.5 rounded-full mb-3">
                  Step {item.step}
                </div>
                <h3 className="text-lg font-semibold mb-2">{item.title}</h3>
                <p className="text-sm text-gray-500 max-w-xs mx-auto">{item.description}</p>
              </div>
            ))}
          </div>
          <div className="text-center mt-10">
            <button
              onClick={handlePlay}
              disabled={loading}
              className="rounded-lg bg-indigo-600 px-8 py-3.5 text-base font-semibold hover:bg-indigo-500 transition-all hover:scale-[1.02] hover:shadow-[0_0_20px_rgba(99,102,241,0.4)] disabled:opacity-50"
            >
              {loading ? "Starting..." : "Try It Now -- Free"}
            </button>
          </div>
        </div>
      </section>

      {/* AI Section */}
      <section id="ai" className="py-16 sm:py-24 relative overflow-hidden">
        <div className="mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8">
          <div className="max-w-3xl mx-auto">
            <div className="text-center mb-10">
              <div className="inline-flex h-14 w-14 items-center justify-center rounded-2xl bg-gray-900 border border-gray-800 text-2xl mb-5">
                🧠
              </div>
              <h2 className="text-3xl sm:text-[44px] font-bold leading-tight tracking-[-1.2px] mb-4">
                Powered by Claude
              </h2>
              <p className="text-gray-400 text-lg">
                The AI opponent uses Claude Haiku to evaluate each move --
                it sees the board and thinks about where to place every piece.
              </p>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
              {[
                { icon: "⚡", title: "Fast", desc: "Haiku responds in under 500ms per move." },
                { icon: "🎯", title: "Smart", desc: "Evaluates every possible placement before choosing." },
                { icon: "🔄", title: "Adaptive", desc: "Falls back to heuristics at high speeds so it never freezes." },
              ].map((item) => (
                <div key={item.title} className="rounded-xl border border-gray-800/50 bg-gray-900/30 p-5 text-center">
                  <span className="text-2xl mb-2 block">{item.icon}</span>
                  <h3 className="text-base font-semibold mb-1">{item.title}</h3>
                  <p className="text-sm text-gray-500">{item.desc}</p>
                </div>
              ))}
            </div>
          </div>
        </div>
        <div className="absolute -bottom-20 -right-20 h-[300px] w-[300px] rounded-full bg-indigo-600/5 blur-[80px]" />
      </section>

      {/* Final CTA */}
      <section className="py-16 sm:py-24">
        <div className="mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8">
          <div className="max-w-2xl mx-auto text-center rounded-2xl border border-gray-800/50 bg-gray-900/30 p-10 sm:p-16 relative overflow-hidden">
            <div className="relative z-10">
              <span className="text-4xl mb-5 block">🎮</span>
              <h2 className="text-3xl sm:text-4xl font-bold tracking-[-1.2px] mb-4">
                Ready to Play?
              </h2>
              <p className="text-gray-400 text-lg mb-8">
                No account needed. Click play and challenge the AI right now.
              </p>
              <button
                onClick={handlePlay}
                disabled={loading}
                className="rounded-lg bg-indigo-600 px-10 py-4 text-lg font-semibold hover:bg-indigo-500 transition-all hover:scale-[1.02] hover:shadow-[0_0_20px_rgba(99,102,241,0.4)] disabled:opacity-50"
              >
                {loading ? "Starting..." : "Play Now"}
              </button>
              <p className="mt-4 text-sm text-gray-600">
                No sign-up. No download. Just Tetris.
              </p>
            </div>
            <div className="absolute top-0 right-0 h-40 w-40 rounded-full bg-cyan-500/5 blur-[60px]" />
            <div className="absolute bottom-0 left-0 h-40 w-40 rounded-full bg-purple-500/5 blur-[60px]" />
          </div>
        </div>
      </section>

      <Footer />
    </div>
  );
}
