import { motion, useReducedMotion } from "motion/react";
import { useState } from "react";
import type { Starship } from "../../api/generated";

interface Props {
  starship: Starship;
}

// A small picture beside the name in the table; decorative, since the name is right there.
export function ShipThumb({ starship }: Props) {
  const [failed, setFailed] = useState(false);
  if (starship.picture === null || failed) {
    return (
      <span className="ship-thumb ship-thumb-empty" aria-hidden="true">
        {starship.name.charAt(0)}
      </span>
    );
  }
  return (
    <img
      className="ship-thumb"
      src={starship.picture.url}
      alt=""
      loading="lazy"
      decoding="async"
      onError={() => {
        setFailed(true);
      }}
    />
  );
}

// The ship's picture, large, drifting gently in space, credited to its source.
export function ShipHero({ starship }: Props) {
  const reduceMotion = useReducedMotion() === true;
  const [loaded, setLoaded] = useState(false);
  const [failed, setFailed] = useState(false);
  const picture = failed ? null : starship.picture;

  return (
    <figure className="mb-0">
      <div className="ship-hero">
        {picture === null ? (
          <p className="ship-hero-empty mb-0">No picture of the {starship.name} on file</p>
        ) : (
          <motion.img
            key={picture.url}
            src={picture.url}
            alt={starship.name}
            className="ship-hero-img"
            initial={{ opacity: 0, scale: reduceMotion ? 1 : 0.96 }}
            animate={
              loaded
                ? reduceMotion
                  ? { opacity: 1 }
                  : { opacity: 1, scale: 1, y: [0, -6, 0] }
                : { opacity: 0 }
            }
            transition={
              reduceMotion
                ? { duration: 0.2 }
                : {
                    opacity: { duration: 0.4 },
                    scale: { duration: 0.5 },
                    y: { duration: 6, repeat: Infinity, ease: "easeInOut" },
                  }
            }
            onLoad={() => {
              setLoaded(true);
            }}
            onError={() => {
              setFailed(true);
            }}
          />
        )}
      </div>
      {picture !== null && (
        <figcaption className="ship-credit small">
          Picture:{" "}
          <a href={picture.creditUrl} target="_blank" rel="noreferrer">
            Wookieepedia · {picture.creditTitle}
          </a>
        </figcaption>
      )}
    </figure>
  );
}
