import * as THREE from "three";

// TIE Advanced x1, after its reference picture: a ball cockpit with an octagonal window, a boxy
// rear fuselage, and bent wings: each an upper and a lower solar panel folding in toward the body.
const HULL = new THREE.MeshStandardMaterial({ color: 0x8fa0b3, metalness: 0.45, roughness: 0.5 });
const FRAME = new THREE.MeshStandardMaterial({ color: 0x9aaabb, metalness: 0.5, roughness: 0.45 });
const PANEL = new THREE.MeshStandardMaterial({ color: 0x15181d, metalness: 0.3, roughness: 0.85 });
const GLASS = new THREE.MeshStandardMaterial({ color: 0x0b0d10, metalness: 0.9, roughness: 0.15 });
const DARK = new THREE.MeshStandardMaterial({ color: 0x3a4350, metalness: 0.5, roughness: 0.6 });

const WING_ROOT_X = 1.55; // where each wing's bend meets the fuselage
const PANEL_SPAN = 2.9; // bend to tip
const PANEL_TILT = 0.36; // radians each panel folds in toward the body
const THICKNESS = 0.07;

// The panel outline in its own plane: u runs fore (+) to aft (-), v from the bend to the tip.
function panelShape(inset: number): THREE.Shape {
  const s = new THREE.Shape();
  s.moveTo(2.2 - inset, inset);
  s.lineTo(-3.0 + inset, inset);
  s.lineTo(-2.0 + inset * 0.6, PANEL_SPAN - inset);
  s.lineTo(1.1 - inset * 0.6, PANEL_SPAN - inset);
  s.closePath();
  return s;
}

function extrude(shape: THREE.Shape, depth: number): THREE.ExtrudeGeometry {
  return new THREE.ExtrudeGeometry(shape, { depth, bevelEnabled: false });
}

// One panel: a grey frame, dark solar cells on both faces, and ribs dividing the cells.
function panel(): THREE.Group {
  const g = new THREE.Group();
  const frame = new THREE.Mesh(extrude(panelShape(0), THICKNESS), FRAME);
  frame.position.z = -THICKNESS / 2;
  g.add(frame);
  for (const side of [1, -1]) {
    const cells = new THREE.Mesh(extrude(panelShape(0.16), 0.01), PANEL);
    cells.position.z = side * (THICKNESS / 2 + 0.005) - 0.005;
    g.add(cells);
  }
  for (const u of [-1.45, 0.05]) {
    const rib = new THREE.Mesh(
      new THREE.BoxGeometry(0.09, PANEL_SPAN * 0.97, THICKNESS * 1.6),
      FRAME,
    );
    rib.position.set(u, PANEL_SPAN / 2, 0);
    rib.rotation.z = -0.12;
    g.add(rib);
  }
  // Panel space (u, v, thickness) to ship space (z, y, x).
  g.rotation.y = -Math.PI / 2;
  return g;
}

function wing(side: 1 | -1): THREE.Group {
  const w = new THREE.Group();
  for (const up of [1, -1]) {
    const holder = new THREE.Group();
    const p = panel();
    p.scale.y = up;
    holder.add(p);
    holder.rotation.z = side * up * PANEL_TILT;
    w.add(holder);
  }
  // The bend: a strut along the fold line.
  const strut = new THREE.Mesh(new THREE.BoxGeometry(0.22, 0.26, 5.0), FRAME);
  strut.position.z = -0.4;
  w.add(strut);
  w.position.x = side * WING_ROOT_X;
  w.rotation.z = 0;
  return w;
}

function cockpit(): THREE.Group {
  const g = new THREE.Group();
  g.add(new THREE.Mesh(new THREE.SphereGeometry(0.95, 48, 32), HULL));
  // The window: dark glass behind an octagonal frame with eight spokes.
  const glass = new THREE.Mesh(new THREE.CircleGeometry(0.5, 8), GLASS);
  glass.position.z = 0.86;
  g.add(glass);
  const ring = new THREE.Mesh(new THREE.TorusGeometry(0.5, 0.06, 8, 8), DARK);
  ring.position.z = 0.88;
  ring.rotation.z = Math.PI / 8;
  g.add(ring);
  const hub = new THREE.Mesh(new THREE.TorusGeometry(0.17, 0.045, 8, 8), DARK);
  hub.position.z = 0.9;
  hub.rotation.z = Math.PI / 8;
  g.add(hub);
  for (let i = 0; i < 8; i++) {
    const spoke = new THREE.Mesh(new THREE.BoxGeometry(0.05, 0.33, 0.05), DARK);
    const a = (i / 8) * Math.PI * 2;
    spoke.position.set(Math.cos(a) * 0.33, Math.sin(a) * 0.33, 0.89);
    spoke.rotation.z = a - Math.PI / 2;
    g.add(spoke);
  }
  return g;
}

function fuselage(): THREE.Group {
  const g = new THREE.Group();
  const body = new THREE.Mesh(new THREE.BoxGeometry(2.6, 1.0, 3.0), HULL);
  body.position.set(0, 0, -1.55);
  g.add(body);
  const deck = new THREE.Mesh(new THREE.BoxGeometry(1.8, 0.35, 2.4), HULL);
  deck.position.set(0, 0.6, -1.7);
  g.add(deck);
  // Vents and panel lines on the upper deck.
  for (let i = 0; i < 5; i++) {
    const vent = new THREE.Mesh(new THREE.BoxGeometry(0.18, 0.06, 0.7), DARK);
    vent.position.set(-0.6 + i * 0.3, 0.8, -1.0);
    g.add(vent);
  }
  const keel = new THREE.Mesh(new THREE.BoxGeometry(1.4, 0.3, 2.2), DARK);
  keel.position.set(0, -0.6, -1.7);
  g.add(keel);
  // Engine glow at the stern.
  for (const x of [-0.55, 0.55]) {
    const engine = new THREE.Mesh(
      new THREE.CircleGeometry(0.22, 24),
      new THREE.MeshBasicMaterial({ color: 0xff6a3d }),
    );
    engine.position.set(x, 0, -3.06);
    engine.rotation.y = Math.PI;
    g.add(engine);
  }
  return g;
}

export function buildTieAdvanced(): THREE.Group {
  const ship = new THREE.Group();
  ship.add(cockpit(), fuselage(), wing(1), wing(-1));
  return ship;
}
