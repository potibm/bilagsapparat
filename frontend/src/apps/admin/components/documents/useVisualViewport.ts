import { useEffect, useState } from "react";

export interface VisualViewport {
  // Distance of the visible area from the top of the page layout (iOS moves it when the keyboard opens).
  top: number;
  height: number;
}

const current = (): VisualViewport => ({
  top: window.visualViewport?.offsetTop ?? 0,
  height: window.visualViewport?.height ?? window.innerHeight,
});

// The part of the page that is actually visible, so elements can stay in view above the on-screen keyboard.
export const useVisualViewport = (): VisualViewport => {
  const [viewport, setViewport] = useState(current);

  useEffect(() => {
    const visual = window.visualViewport;
    if (!visual) return;

    const update = () => setViewport(current());
    visual.addEventListener("resize", update);
    visual.addEventListener("scroll", update);
    return () => {
      visual.removeEventListener("resize", update);
      visual.removeEventListener("scroll", update);
    };
  }, []);

  return viewport;
};
