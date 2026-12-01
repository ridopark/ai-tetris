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
import { playerLabel, playerModel } from "@/lib/players";
import type { PlayerSnapshot } from "@/lib/types";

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

  const [human, ...opponents] = state.players;
  const opponentLines = opponents.reduce((sum, p) => sum + p.linesCleared, 0);

  const cellSize = isMobile ? (isLandscape ? 12 : 16) : 28;
  const opponentCellSize = isMobile ? (isLandscape ? 6 : 7) : 16;

  const opponentBoards = opponents.map((player) => (
    <OpponentBoard key={player.id} player={player} cellSize={opponentCellSize} />
  ));

  if (isMobile && isLandscape) {
    // Landscape mobile: side by side, compact, with touch controls in the middle
    return (
      <>
        {state.state === "over" && (
          <GameOverModal state={state} onPlayAgain={handlePlayAgain} />
        )}
        <div className="flex flex-1 items-center justify-center gap-3 px-2 py-1 overflow-hidden">
          {/* Human board */}
          <div className="flex items-start gap-1">
            <div className="flex flex-col gap-1 mt-3">
              <HoldPiece pieceType={human.hold} />
              <ScorePanel player={human} />
            </div>
            <TetrisBoard player={human} label="You" cellSize={cellSize} />
            <div className="mt-3">
              <NextQueue queue={human.nextQueue.slice(0, 3)} />
            </div>
          </div>

          {/* Touch controls (vertical layout for landscape) */}
          <div className="flex flex-col gap-1 select-none">
            <TouchControls gameId={gameId} />
          </div>

          {/* Opponent boards (compact) */}
          <div className="flex items-start gap-2">{opponentBoards}</div>
        </div>
      </>
    );
  }

  if (isMobile) {
    // Portrait mobile: opponents on top, human below, controls at bottom
    return (
      <>
        {state.state === "over" && (
          <GameOverModal state={state} onPlayAgain={handlePlayAgain} />
        )}
        <DamagePopupDisplay
          humanLines={human.linesCleared}
          aiLines={opponentLines}
        />
        <div className="flex flex-1 flex-col items-center gap-2 py-1 px-2 overflow-auto">
          {/* Opponent boards on top (compact) */}
          <div className="flex w-full items-start justify-around">{opponentBoards}</div>

          {/* Human board */}
          <div className="flex items-start gap-2">
            <div className="flex flex-col gap-1 mt-4">
              <HoldPiece pieceType={human.hold} />
              <ScorePanel player={human} />
            </div>
            <TetrisBoard player={human} label="You" cellSize={cellSize} />
            <div className="mt-4">
              <NextQueue queue={human.nextQueue.slice(0, 3)} />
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
        humanLines={human.linesCleared}
        aiLines={opponentLines}
      />
      <div className="flex flex-1 items-center justify-center gap-8">
        {/* Human side */}
        <div className="flex items-start gap-3">
          <div className="flex flex-col gap-3 mt-6">
            <HoldPiece pieceType={human.hold} />
            <ScorePanel player={human} />
          </div>
          <TetrisBoard player={human} label="You" cellSize={cellSize} />
          <div className="mt-6">
            <NextQueue queue={human.nextQueue} />
          </div>
        </div>

        {/* VS divider */}
        <div className="flex flex-col items-center gap-3">
          <div
            className="text-2xl font-black tracking-wider text-gray-700"
            style={{ textShadow: "0 0 10px rgba(99,102,241,0.3)" }}
          >
            VS
          </div>
          <div className="text-[10px] text-gray-600">
            Difficulty {state.difficulty}/10
          </div>
          <div className="w-px h-[440px] bg-gradient-to-b from-transparent via-gray-800 to-transparent" />
        </div>

        {/* Opponents */}
        <div className="flex items-start gap-6">{opponentBoards}</div>
      </div>
    </>
  );
}

function OpponentBoard({ player, cellSize }: { player: PlayerSnapshot; cellSize: number }) {
  const model = playerModel(player.id);
  return (
    <div className="flex flex-col items-center gap-1">
      <TetrisBoard player={player} label={playerLabel(player.id)} cellSize={cellSize} />
      {model && (
        <div className="text-[8px] font-mono text-gray-600 text-center">{model}</div>
      )}
      <div className="text-[10px] font-mono text-gray-500 text-center">
        {player.score.toLocaleString()} pts
        <br />
        {player.linesCleared} lines
      </div>
    </div>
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
