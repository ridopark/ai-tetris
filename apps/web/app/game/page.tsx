"use client";

import { useSearchParams, useRouter } from "next/navigation";
import { Suspense, useEffect } from "react";
import { useGameState } from "@/hooks/use-game-state";
import { usePlayerInput } from "@/hooks/use-player-input";
import { useSwipe } from "@/hooks/use-swipe";
import { useScreenInfo } from "@/hooks/use-is-mobile";
import { createAndStartGame } from "@/hooks/use-game-actions";
import { TetrisBoard } from "@/components/tetris-board";
import { ScorePanel } from "@/components/score-panel";
import { NextQueue } from "@/components/next-queue";
import { HoldPiece } from "@/components/hold-piece";
import { GameOverModal } from "@/components/game-over-modal";
import { DamagePopupDisplay } from "@/components/damage-popup";
import { TouchControls } from "@/components/touch-controls";
import { initAudio, startMusic } from "@/lib/audio";

function GameContent() {
  const searchParams = useSearchParams();
  const router = useRouter();
  const gameId = searchParams.get("id");
  const state = useGameState(gameId);
  const { isMobile, isLandscape, isTouchDevice } = useScreenInfo();

  usePlayerInput(gameId);
  useSwipe(gameId);

  // Unlock audio on any click/keypress on the game page.
  // If the first GameTick already arrived (SSE) but audio was suspended,
  // this user gesture will unlock the context and start music.
  useEffect(() => {
    const unlock = () => {
      initAudio();
      // Attempt to start music now that we have a user gesture.
      // startMusic() is a no-op if already playing.
      startMusic(140);
    };
    window.addEventListener("click", unlock, { once: true });
    window.addEventListener("keydown", unlock, { once: true });
    window.addEventListener("touchstart", unlock, { once: true });
    return () => {
      window.removeEventListener("click", unlock);
      window.removeEventListener("keydown", unlock);
      window.removeEventListener("touchstart", unlock);
    };
  }, []);

  if (!gameId) {
    return (
      <div className="flex flex-1 items-center justify-center text-gray-600">
        No game ID provided
      </div>
    );
  }

  if (!state) {
    return (
      <div className="flex flex-1 items-center justify-center">
        <div className="text-gray-600 animate-pulse">Connecting...</div>
      </div>
    );
  }

  const handlePlayAgain = async () => {
    const newGameId = await createAndStartGame();
    router.push(`/game?id=${newGameId}`);
  };

  const cellSize = isMobile ? (isLandscape ? 12 : 16) : 28;
  const aiCellSize = isMobile ? (isLandscape ? 10 : 12) : 28;

  if (isMobile && isLandscape) {
    // Landscape mobile: side by side, compact, with touch controls on the right
    return (
      <>
        {state.state === "over" && (
          <GameOverModal state={state} onPlayAgain={handlePlayAgain} />
        )}
        <div className="flex flex-1 items-center justify-center gap-3 px-2 py-1 overflow-hidden">
          {/* Human board */}
          <div className="flex items-start gap-1">
            <div className="flex flex-col gap-1 mt-3">
              <HoldPiece pieceType={state.human.hold} />
              <ScorePanel player={state.human} />
            </div>
            <TetrisBoard player={state.human} label="You" cellSize={cellSize} />
            <div className="mt-3">
              <NextQueue queue={state.human.nextQueue.slice(0, 3)} />
            </div>
          </div>

          {/* Touch controls (vertical layout for landscape) */}
          <div className="flex flex-col gap-1 select-none">
            <TouchControls gameId={gameId} />
          </div>

          {/* AI board (compact) */}
          <div className="flex items-start gap-1">
            <TetrisBoard player={state.ai} label="AI" cellSize={aiCellSize} />
            <div className="flex flex-col gap-1 mt-3 text-xs">
              <ScorePanel player={state.ai} />
            </div>
          </div>
        </div>
      </>
    );
  }

  if (isMobile) {
    // Portrait mobile: AI on top, human below, controls at bottom
    return (
      <>
        {state.state === "over" && (
          <GameOverModal state={state} onPlayAgain={handlePlayAgain} />
        )}
        <DamagePopupDisplay
          humanLines={state.human.linesCleared}
          aiLines={state.ai.linesCleared}
        />
        <div className="flex flex-1 flex-col items-center gap-2 py-1 px-2 overflow-auto">
          {/* AI board on top (compact) */}
          <div className="flex items-start gap-2">
            <TetrisBoard player={state.ai} label="AI" cellSize={aiCellSize} />
            <div className="flex flex-col gap-1 mt-4 text-xs">
              <ScorePanel player={state.ai} />
              {state.aiMode === "haiku" ? (
                <div className="text-[8px] text-indigo-400 text-center">Claude Haiku</div>
              ) : (
                <div className="text-[8px] text-gray-600 text-center">Heuristic</div>
              )}
            </div>
          </div>

          {/* Human board */}
          <div className="flex items-start gap-2">
            <div className="flex flex-col gap-1 mt-4">
              <HoldPiece pieceType={state.human.hold} />
              <ScorePanel player={state.human} />
            </div>
            <TetrisBoard player={state.human} label="You" cellSize={cellSize} />
            <div className="mt-4">
              <NextQueue queue={state.human.nextQueue.slice(0, 3)} />
            </div>
          </div>

          {/* Touch controls */}
          <TouchControls gameId={gameId} />
        </div>
      </>
    );
  }

  // Desktop layout
  return (
    <>
      {state.state === "over" && (
        <GameOverModal state={state} onPlayAgain={handlePlayAgain} />
      )}
      <DamagePopupDisplay
        humanLines={state.human.linesCleared}
        aiLines={state.ai.linesCleared}
      />
      <div className="flex flex-1 items-center justify-center gap-8">
        {/* Human side */}
        <div className="flex items-start gap-3">
          <div className="flex flex-col gap-3 mt-6">
            <HoldPiece pieceType={state.human.hold} />
            <ScorePanel player={state.human} />
          </div>
          <TetrisBoard player={state.human} label="You" cellSize={cellSize} />
          <div className="mt-6">
            <NextQueue queue={state.human.nextQueue} />
          </div>
        </div>

        {/* VS divider with AI info */}
        <div className="flex flex-col items-center gap-3">
          <div
            className="text-2xl font-black tracking-wider text-gray-700"
            style={{ textShadow: "0 0 10px rgba(99,102,241,0.3)" }}
          >
            VS
          </div>
          <div className="flex flex-col items-center gap-1.5 text-center">
            {state.aiMode === "haiku" ? (
              <div className="rounded-full bg-indigo-600/20 border border-indigo-500/30 px-3 py-1 text-[10px] text-indigo-300 font-semibold">
                Powered by Claude Haiku
              </div>
            ) : (
              <div className="rounded-full bg-gray-800/50 border border-gray-700/30 px-3 py-1 text-[10px] text-gray-500 font-semibold">
                Heuristic Mode
              </div>
            )}
            <div className="text-[10px] text-gray-600">
              Difficulty {state.difficulty}/10
            </div>
          </div>
          <div className="w-px h-[440px] bg-gradient-to-b from-transparent via-gray-800 to-transparent" />
        </div>

        {/* AI side */}
        <div className="flex items-start gap-3">
          <div className="mt-6">
            <NextQueue queue={state.ai.nextQueue} />
          </div>
          <TetrisBoard player={state.ai} label="AI" cellSize={cellSize} />
          <div className="flex flex-col gap-3 mt-6">
            <HoldPiece pieceType={state.ai.hold} />
            <ScorePanel player={state.ai} />
          </div>
        </div>
      </div>
    </>
  );
}

export default function GamePage() {
  return (
    <main className="flex flex-1 flex-col bg-gray-950 text-white">
      <Suspense
        fallback={
          <div className="flex flex-1 items-center justify-center text-gray-600">
            Loading...
          </div>
        }
      >
        <GameContent />
      </Suspense>
    </main>
  );
}
