import { animate, useReducedMotion } from "motion/react";
import { useEffect, useRef } from "react";

// Tweens the displayed number to `value` instead of jumping.
export function AnimatedCount({ value }: { value: number }) {
  const node = useRef<HTMLSpanElement>(null);
  const shown = useRef(value);
  const reduceMotion = useReducedMotion() === true;

  useEffect(() => {
    const el = node.current;
    if (el === null) {
      return;
    }
    if (reduceMotion) {
      el.textContent = String(value);
      shown.current = value;
      return;
    }
    const controls = animate(shown.current, value, {
      duration: 0.4,
      ease: "easeOut",
      onUpdate: (latest) => {
        shown.current = latest;
        el.textContent = String(Math.round(latest));
      },
    });
    return () => {
      controls.stop();
    };
  }, [value, reduceMotion]);

  return <span ref={node}>{value}</span>;
}
