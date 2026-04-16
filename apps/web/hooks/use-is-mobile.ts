"use client";

import { useEffect, useState } from "react";

interface ScreenInfo {
  isMobile: boolean;
  isLandscape: boolean;
  isTouchDevice: boolean;
}

export function useScreenInfo(): ScreenInfo {
  const [info, setInfo] = useState<ScreenInfo>({
    isMobile: false,
    isLandscape: false,
    isTouchDevice: false,
  });

  useEffect(() => {
    function check() {
      const w = window.innerWidth;
      const h = window.innerHeight;
      const touch = "ontouchstart" in window || navigator.maxTouchPoints > 0;
      setInfo({
        isMobile: w < 768 || (touch && (w < 1024 || h < 500)),
        isLandscape: w > h,
        isTouchDevice: touch,
      });
    }
    check();
    window.addEventListener("resize", check);
    window.addEventListener("orientationchange", check);
    return () => {
      window.removeEventListener("resize", check);
      window.removeEventListener("orientationchange", check);
    };
  }, []);

  return info;
}

// Keep backward compat
export function useIsMobile(breakpoint = 768) {
  const { isMobile } = useScreenInfo();
  void breakpoint;
  return isMobile;
}
