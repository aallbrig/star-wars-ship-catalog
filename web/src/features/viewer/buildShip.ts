import * as THREE from "three";
import type { Blueprint } from "./blueprint";

// Builds a stylised ship from a Blueprint. Every ship is about 4 units long so the camera framing
// is the same; the real length is shown as text instead.

function rng(seed: number) {
  let s = seed || 1;
  return () => {
    s = (Math.imul(s, 1664525) + 1013904223) >>> 0;
    return s / 0x100000000;
  };
}

function materials(bp: Blueprint) {
  return {
    hull: new THREE.MeshStandardMaterial({ color: bp.hullColor, metalness: 0.6, roughness: 0.35 }),
    accent: new THREE.MeshStandardMaterial({
      color: bp.accentColor,
      metalness: 0.3,
      roughness: 0.5,
    }),
    glass: new THREE.MeshStandardMaterial({ color: "#0b1d33", metalness: 0.9, roughness: 0.1 }),
    glow: new THREE.MeshBasicMaterial({
      color: new THREE.Color("#7cc8ff").multiplyScalar(0.4 + bp.engineGlow * 1.6),
    }),
  };
}

type Mats = ReturnType<typeof materials>;

function mesh(geometry: THREE.BufferGeometry, material: THREE.Material, x = 0, y = 0, z = 0) {
  const m = new THREE.Mesh(geometry, material);
  m.position.set(x, y, z);
  return m;
}

// Engines sit on the ship's rear face (positive z), spread across `width`.
function engines(group: THREE.Group, bp: Blueprint, mats: Mats, z: number, width: number, y = 0) {
  for (let i = 0; i < bp.engines; i++) {
    const x = bp.engines === 1 ? 0 : -width / 2 + (width * i) / (bp.engines - 1);
    const nozzle = mesh(new THREE.CylinderGeometry(0.16, 0.2, 0.3, 16), mats.hull, x, y, z);
    nozzle.rotation.x = Math.PI / 2;
    const flame = mesh(new THREE.CircleGeometry(0.15, 16), mats.glow, x, y, z + 0.16);
    group.add(nozzle, flame);
  }
}

function fighter(g: THREE.Group, bp: Blueprint, m: Mats, r: () => number) {
  const body = mesh(new THREE.CylinderGeometry(0.22, 0.32, 3, 12), m.hull);
  body.rotation.x = Math.PI / 2;
  const nose = mesh(new THREE.ConeGeometry(0.22, 1, 12), m.hull, 0, 0, -2);
  nose.rotation.x = -Math.PI / 2;
  const canopy = mesh(
    new THREE.SphereGeometry(0.22, 16, 8, 0, Math.PI * 2, 0, Math.PI / 2),
    m.glass,
    0,
    0.18,
    -0.6,
  );
  canopy.scale.set(1, 0.8, 2);
  g.add(body, nose, canopy);
  const span = 1.6 + r() * 1.2;
  const sweep = r() * 0.6;
  for (const side of [-1, 1]) {
    for (const tilt of [-1, 1]) {
      const wing = mesh(
        new THREE.BoxGeometry(span, 0.05, 0.7),
        m.accent,
        (side * span) / 2,
        0,
        0.6,
      );
      wing.rotation.z = side * tilt * 0.18;
      wing.rotation.y = side * sweep * 0.5;
      g.add(wing);
    }
  }
  engines(g, bp, m, 1.55, 0.5);
}

function freighter(g: THREE.Group, bp: Blueprint, m: Mats, r: () => number) {
  const disc = mesh(new THREE.CylinderGeometry(1.7, 1.8, 0.45, 40), m.hull);
  const dome = mesh(
    new THREE.SphereGeometry(0.7, 24, 12, 0, Math.PI * 2, 0, Math.PI / 2),
    m.accent,
    0,
    0.2,
    0,
  );
  dome.scale.y = 0.4;
  const cockpit = mesh(new THREE.CylinderGeometry(0.22, 0.22, 1.1, 16), m.hull, 1.75, 0, -0.6);
  cockpit.rotation.x = Math.PI / 2;
  g.add(disc, dome, cockpit);
  const gap = 0.35 + r() * 0.3;
  for (const side of [-1, 1]) {
    g.add(mesh(new THREE.BoxGeometry(0.45, 0.3, 1.4), m.hull, side * gap, 0, -1.9));
  }
  engines(g, bp, m, 1.8, 1.6);
}

function capital(g: THREE.Group, bp: Blueprint, m: Mats, r: () => number) {
  const wedge = mesh(new THREE.ConeGeometry(1.6, 4.2, 3), m.hull);
  wedge.rotation.x = -Math.PI / 2;
  wedge.rotation.y = Math.PI;
  wedge.scale.set(1, 1, 0.28);
  const tower = mesh(new THREE.BoxGeometry(0.9, 0.5, 0.5), m.accent, 0, 0.55, 1.3);
  const bridge = mesh(new THREE.BoxGeometry(1.3 + r() * 0.4, 0.12, 0.25), m.hull, 0, 0.86, 1.35);
  g.add(wedge, tower, bridge);
  engines(g, bp, m, 2.15, 1.8);
}

function cruiser(g: THREE.Group, bp: Blueprint, m: Mats, r: () => number) {
  const body = mesh(new THREE.CylinderGeometry(0.4, 0.55, 3.4, 16), m.hull);
  body.rotation.x = Math.PI / 2;
  const head = mesh(new THREE.BoxGeometry(1.3 + r() * 0.6, 0.5, 0.7), m.accent, 0, 0, -1.8);
  const fin = mesh(new THREE.BoxGeometry(0.05, 0.6, 1.2), m.hull, 0, 0.55, 0.8);
  g.add(body, head, fin);
  engines(g, bp, m, 1.75, 0.9);
}

function station(g: THREE.Group, _bp: Blueprint, m: Mats) {
  const sphere = mesh(new THREE.SphereGeometry(1.8, 48, 32), m.hull);
  const trench = mesh(new THREE.TorusGeometry(1.8, 0.04, 8, 96), m.glass);
  trench.rotation.x = Math.PI / 2;
  const dish = mesh(new THREE.CircleGeometry(0.45, 32), m.accent, 0.75, 0.75, 1.48);
  dish.lookAt(new THREE.Vector3(1.4, 1.4, 2.8));
  g.add(sphere, trench, dish);
}

function yacht(g: THREE.Group, bp: Blueprint, m: Mats) {
  const body = mesh(new THREE.SphereGeometry(1, 32, 16), m.accent);
  body.scale.set(0.45, 0.25, 2);
  const spine = mesh(new THREE.BoxGeometry(0.06, 0.06, 4.2), m.hull, 0, 0.1, 0);
  g.add(body, spine);
  engines(g, bp, m, 2.05, 0.3);
}

function transport(g: THREE.Group, bp: Blueprint, m: Mats, r: () => number) {
  const body = mesh(new THREE.BoxGeometry(1.1, 0.7, 3), m.hull);
  const nose = mesh(new THREE.CylinderGeometry(0.35, 0.55, 0.8, 4), m.accent, 0, 0, -1.9);
  nose.rotation.x = -Math.PI / 2;
  nose.rotation.y = Math.PI / 4;
  g.add(body, nose);
  const podX = 0.8 + r() * 0.3;
  for (const side of [-1, 1]) {
    g.add(mesh(new THREE.BoxGeometry(0.35, 0.35, 2), m.accent, side * podX, -0.1, 0.3));
  }
  engines(g, bp, m, 1.55, 1.2);
}

export function buildShip(bp: Blueprint): THREE.Group {
  const group = new THREE.Group();
  const mats = materials(bp);
  const random = rng(bp.seed);
  switch (bp.hull) {
    case "fighter":
      fighter(group, bp, mats, random);
      break;
    case "freighter":
      freighter(group, bp, mats, random);
      break;
    case "capital":
      capital(group, bp, mats, random);
      break;
    case "cruiser":
      cruiser(group, bp, mats, random);
      break;
    case "station":
      station(group, bp, mats);
      break;
    case "yacht":
      yacht(group, bp, mats);
      break;
    case "transport":
      transport(group, bp, mats, random);
      break;
  }
  return group;
}

export function starfield(count: number, seed: number): THREE.Points {
  const random = rng(seed);
  const positions = new Float32Array(count * 3);
  for (let i = 0; i < count; i++) {
    const radius = 30 + random() * 30;
    const theta = random() * Math.PI * 2;
    const phi = Math.acos(2 * random() - 1);
    positions[i * 3] = radius * Math.sin(phi) * Math.cos(theta);
    positions[i * 3 + 1] = radius * Math.sin(phi) * Math.sin(theta);
    positions[i * 3 + 2] = radius * Math.cos(phi);
  }
  const geometry = new THREE.BufferGeometry();
  geometry.setAttribute("position", new THREE.BufferAttribute(positions, 3));
  return new THREE.Points(geometry, new THREE.PointsMaterial({ color: "#ffffff", size: 0.12 }));
}

export function dispose(object: THREE.Object3D) {
  object.traverse((child) => {
    if (!(child instanceof THREE.Mesh || child instanceof THREE.Points)) {
      return;
    }
    // three types these as any; narrow before use.
    const geometry: unknown = child.geometry;
    if (geometry instanceof THREE.BufferGeometry) {
      geometry.dispose();
    }
    const material: unknown = child.material;
    const materials: unknown[] = Array.isArray(material) ? material : [material];
    for (const m of materials) {
      if (m instanceof THREE.Material) {
        m.dispose();
      }
    }
  });
}
