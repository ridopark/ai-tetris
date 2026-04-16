"use client";

import { useEffect, useState } from "react";

interface DamagePopup {
  id: number;
  lines: number;
  side: "human" | "ai";
}

interface DamagePopupDisplayProps {
  humanLines: number;
  aiLines: number;
}

let popupId = 0;

export function DamagePopupDisplay({ humanLines, aiLines }: DamagePopupDisplayProps) {
  const [popups, setPopups] = useState<DamagePopup[]>([]);
  const [prevHuman, setPrevHuman] = useState(humanLines);
  const [prevAI, setPrevAI] = useState(aiLines);

  useEffect(() => {
    if (humanLines > prevHuman) {
      const diff = humanLines - prevHuman;
      if (diff >= 2) {
        setPopups((p) => [...p, { id: ++popupId, lines: diff, side: "human" }]);
      }
    }
    setPrevHuman(humanLines);
  }, [humanLines, prevHuman]);

  useEffect(() => {
    if (aiLines > prevAI) {
      const diff = aiLines - prevAI;
      if (diff >= 2) {
        setPopups((p) => [...p, { id: ++popupId, lines: diff, side: "ai" }]);
      }
    }
    setPrevAI(aiLines);
  }, [aiLines, prevAI]);

  useEffect(() => {
    if (popups.length === 0) return;
    const timer = setTimeout(() => {
      setPopups((p) => p.slice(1));
    }, 1200);
    return () => clearTimeout(timer);
  }, [popups]);

  return (
    <>
      {popups.map((popup) => (
        <div
          key={popup.id}
          className="fixed z-40 pointer-events-none animate-[damageFloat_1.2s_ease-out_forwards]"
          style={{
            left: popup.side === "human" ? "30%" : "70%",
            top: "40%",
            transform: "translateX(-50%)",
          }}
        >
          <div
            className="text-5xl font-black"
            style={{
              color: popup.side === "human" ? "#51f74b" : "#f74b4b",
              textShadow: `0 0 20px ${popup.side === "human" ? "rgba(81,247,75,0.8)" : "rgba(247,75,75,0.8)"}`,
            }}
          >
            +{popup.lines}
          </div>
        </div>
      ))}
    </>
  );
}
