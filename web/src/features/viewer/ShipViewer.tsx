import { useEffect, useRef, useState } from "react";
import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import type { Starship } from "../../api/generated";
import { blueprintFor } from "./blueprint";
import { buildShip, dispose, starfield } from "./buildShip";

interface Props {
  starship: Starship;
}

function webglAvailable(): boolean {
  const canvas = document.createElement("canvas");
  return canvas.getContext("webgl2") !== null || canvas.getContext("webgl") !== null;
}

function prefersReducedMotion(): boolean {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

// A rotating, draggable 3D ship generated from the Starship's data. Loaded lazily: three.js is
// only fetched when a ship is first opened.
export default function ShipViewer({ starship }: Props) {
  const host = useRef<HTMLDivElement>(null);
  const [supported] = useState(webglAvailable);

  useEffect(() => {
    const el = host.current;
    if (el === null || !supported) {
      return;
    }
    const renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true });
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
    el.appendChild(renderer.domElement);

    const scene = new THREE.Scene();
    const camera = new THREE.PerspectiveCamera(40, 1, 0.1, 200);
    camera.position.set(5.5, 3, 6.5);
    scene.add(new THREE.HemisphereLight("#cfe3ff", "#1a1020", 1.4));
    const sun = new THREE.DirectionalLight("#ffffff", 2.2);
    sun.position.set(5, 8, 4);
    scene.add(sun);

    const blueprint = blueprintFor(starship);
    const ship = buildShip(blueprint);
    const stars = starfield(600, blueprint.seed);
    scene.add(ship, stars);

    const controls = new OrbitControls(camera, renderer.domElement);
    controls.enableDamping = true;
    controls.enablePan = false;
    controls.minDistance = 4;
    controls.maxDistance = 14;
    controls.autoRotate = !prefersReducedMotion();
    controls.autoRotateSpeed = 1.6;

    const resize = () => {
      const { clientWidth, clientHeight } = el;
      renderer.setSize(clientWidth, clientHeight, false);
      camera.aspect = clientWidth / Math.max(clientHeight, 1);
      camera.updateProjectionMatrix();
    };
    const observer = new ResizeObserver(resize);
    observer.observe(el);
    resize();

    renderer.setAnimationLoop(() => {
      controls.update();
      renderer.render(scene, camera);
    });

    return () => {
      renderer.setAnimationLoop(null);
      observer.disconnect();
      controls.dispose();
      dispose(scene);
      renderer.dispose();
      renderer.domElement.remove();
    };
  }, [starship, supported]);

  if (!supported) {
    return <p className="text-body-secondary p-3">3D view unavailable on this device.</p>;
  }
  return (
    <div
      ref={host}
      className="ship-viewer"
      role="img"
      aria-label={`3D model of the ${starship.name}, generated from its data`}
    />
  );
}
