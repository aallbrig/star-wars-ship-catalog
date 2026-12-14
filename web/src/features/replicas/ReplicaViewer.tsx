import { useEffect, useRef, useState } from "react";
import * as THREE from "three";
import { GLTFLoader } from "three/addons/loaders/GLTFLoader.js";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import { buildDeathStar } from "./deathStar";
import type { BuiltReplicaId, Replica } from "./replicas";
import { buildTieAdvanced } from "./tieAdvanced";

const BUILDERS: Record<BuiltReplicaId, () => THREE.Object3D> = {
  "9": buildDeathStar,
  "13": buildTieAdvanced,
};

const FIT_SIZE = 6;

interface Props {
  replica: Replica;
  name: string;
}

function starfield(): THREE.Points {
  const positions = new Float32Array(1500 * 3);
  for (let i = 0; i < positions.length; i += 3) {
    const v = new THREE.Vector3().randomDirection().multiplyScalar(60 + Math.random() * 40);
    positions.set([v.x, v.y, v.z], i);
  }
  const geometry = new THREE.BufferGeometry();
  geometry.setAttribute("position", new THREE.BufferAttribute(positions, 3));
  return new THREE.Points(
    geometry,
    new THREE.PointsMaterial({ color: 0xffffff, size: 0.25, sizeAttenuation: true }),
  );
}

// Centres the object on the origin and scales it so its largest side is FIT_SIZE.
function fit(object: THREE.Object3D) {
  const box = new THREE.Box3().setFromObject(object);
  const size = box.getSize(new THREE.Vector3());
  const scale = FIT_SIZE / Math.max(size.x, size.y, size.z, 1e-6);
  object.scale.multiplyScalar(scale);
  const centre = new THREE.Box3().setFromObject(object).getCenter(new THREE.Vector3());
  object.position.sub(centre);
}

function dispose(root: THREE.Object3D) {
  root.traverse((node) => {
    if (node instanceof THREE.Mesh || node instanceof THREE.Points) {
      const geometry: unknown = node.geometry;
      if (geometry instanceof THREE.BufferGeometry) {
        geometry.dispose();
      }
      const materials: unknown = node.material;
      for (const m of Array.isArray(materials) ? materials : [materials]) {
        if (m instanceof THREE.Material) {
          for (const value of Object.values(m)) {
            if (value instanceof THREE.Texture) {
              value.dispose();
            }
          }
          m.dispose();
        }
      }
    }
  });
}

type Status = "loading" | "ready" | "failed";

export default function ReplicaViewer({ replica, name }: Props) {
  const host = useRef<HTMLDivElement>(null);
  const [status, setStatus] = useState<Status>("loading");

  useEffect(() => {
    const el = host.current;
    if (el === null) {
      return;
    }
    const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true });
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
    renderer.outputColorSpace = THREE.SRGBColorSpace;
    renderer.toneMapping = THREE.ACESFilmicToneMapping;
    el.appendChild(renderer.domElement);

    const scene = new THREE.Scene();
    const camera = new THREE.PerspectiveCamera(40, 1, 0.1, 500);
    camera.position.set(6.5, 3.2, 7.5);
    scene.add(new THREE.HemisphereLight(0xcfe0ff, 0x1a1c24, 1.3));
    const key = new THREE.DirectionalLight(0xffffff, 2.6);
    key.position.set(5, 7, 6);
    const rim = new THREE.DirectionalLight(0x9cc4ff, 1.6);
    rim.position.set(-6, 3, -6);
    scene.add(key, rim, starfield());

    const controls = new OrbitControls(camera, renderer.domElement);
    controls.enableDamping = true;
    controls.enablePan = false;
    controls.minDistance = 4;
    controls.maxDistance = 25;
    controls.autoRotate = !reduceMotion;
    controls.autoRotateSpeed = 1.2;
    controls.addEventListener("start", () => {
      controls.autoRotate = false;
    });

    const resize = () => {
      const { clientWidth, clientHeight } = el;
      renderer.setSize(clientWidth, clientHeight, false);
      camera.aspect = clientWidth / Math.max(clientHeight, 1);
      camera.updateProjectionMatrix();
    };
    const observer = new ResizeObserver(resize);
    observer.observe(el);
    resize();

    let cancelled = false;
    const show = (object: THREE.Object3D) => {
      if (cancelled) {
        dispose(object);
        return;
      }
      fit(object);
      scene.add(object);
      setStatus("ready");
    };
    if (replica.kind === "built") {
      show(BUILDERS[replica.id]());
    } else {
      new GLTFLoader().load(
        replica.url,
        (gltf) => {
          show(gltf.scene);
        },
        undefined,
        () => {
          if (!cancelled) {
            setStatus("failed");
          }
        },
      );
    }

    renderer.setAnimationLoop(() => {
      controls.update();
      renderer.render(scene, camera);
    });

    return () => {
      cancelled = true;
      renderer.setAnimationLoop(null);
      observer.disconnect();
      controls.dispose();
      dispose(scene);
      renderer.dispose();
      renderer.domElement.remove();
    };
  }, [replica]);

  return (
    <div className="replica-viewer" ref={host} role="img" aria-label={`3D replica of the ${name}`}>
      {status === "loading" && (
        <div className="replica-status">
          <div className="spinner-border text-light" role="status">
            <span className="visually-hidden">Loading 3D replica…</span>
          </div>
        </div>
      )}
      {status === "failed" && (
        <p className="replica-status mb-0">The 3D replica could not be loaded.</p>
      )}
      {status === "ready" && (
        <span className="replica-hint small">Drag to rotate · pinch to zoom</span>
      )}
    </div>
  );
}
