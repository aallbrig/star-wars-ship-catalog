import { AnimatePresence, motion, useReducedMotion } from "motion/react";
import { useEffect, useId, useState } from "react";
import { useGetCurrentUserQuery } from "../../api/generated";
import { ReplicaFlagLink } from "../flags/ReplicaFlagLink";

function signOut() {
  window.location.assign("/oauth2/sign_out?rd=%2F");
}

// Wide screens: the user and Sign out inline. Phones: a menu button opening a panel with the
// user, the 3D replicas flag and Sign out.
export function UserMenu() {
  const { data } = useGetCurrentUserQuery();
  const [open, setOpen] = useState(false);
  const panelId = useId();
  const reduceMotion = useReducedMotion() === true;

  useEffect(() => {
    if (!open) {
      return;
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setOpen(false);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
    };
  }, [open]);

  if (data === undefined) {
    return null;
  }
  return (
    <>
      <div className="d-none d-md-flex align-items-center gap-2 text-light small">
        <span title={data.email}>{data.name}</span>
        <button type="button" className="btn btn-outline-light btn-sm" onClick={signOut}>
          Sign out
        </button>
      </div>
      <button
        type="button"
        className="navbar-toggler d-md-none border-0"
        aria-label="Menu"
        aria-expanded={open}
        aria-controls={panelId}
        onClick={() => {
          setOpen((o) => !o);
        }}
      >
        <span className="navbar-toggler-icon" />
      </button>
      <AnimatePresence>
        {open && (
          <motion.div
            id={panelId}
            className="mobile-menu d-md-none"
            initial={reduceMotion ? { opacity: 0 } : { opacity: 0, y: -8 }}
            animate={{ opacity: 1, y: 0 }}
            exit={reduceMotion ? { opacity: 0 } : { opacity: 0, y: -8 }}
            transition={{ duration: 0.18 }}
          >
            <div className="text-light">
              <div className="fw-semibold" title={data.email}>
                {data.name}
              </div>
              <div className="small text-white-50">{data.email}</div>
            </div>
            <div className="mobile-menu-flag">
              <ReplicaFlagLink starship={undefined} />
            </div>
            <button type="button" className="btn btn-outline-light w-100" onClick={signOut}>
              Sign out
            </button>
          </motion.div>
        )}
      </AnimatePresence>
    </>
  );
}
