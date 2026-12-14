import * as THREE from "three";

// A grey battle station of panelled plates, its equatorial trench and, in the northern
// hemisphere, the concave superlaser dish, after the Death Star's reference picture.
function plating(): THREE.CanvasTexture {
  const canvas = document.createElement("canvas");
  canvas.width = 2048;
  canvas.height = 1024;
  const ctx = canvas.getContext("2d");
  if (ctx !== null) {
    ctx.fillStyle = "#8a9099";
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    let seed = 7;
    const random = () => {
      seed = (seed * 16807) % 2147483647;
      return seed / 2147483647;
    };
    for (let i = 0; i < 2600; i++) {
      const shade = 110 + Math.floor(random() * 50);
      ctx.fillStyle = `rgb(${String(shade)},${String(shade + 4)},${String(shade + 10)})`;
      ctx.fillRect(random() * 2048, random() * 1024, 8 + random() * 70, 4 + random() * 30);
    }
    ctx.strokeStyle = "rgba(40,44,52,0.55)";
    ctx.lineWidth = 2;
    for (let y = 0; y < 1024; y += 32) {
      ctx.beginPath();
      ctx.moveTo(0, y);
      ctx.lineTo(2048, y);
      ctx.stroke();
    }
    // Lit windows in the city-like surface.
    for (let i = 0; i < 900; i++) {
      ctx.fillStyle = random() > 0.5 ? "#ffe9a8" : "#cfe3ff";
      ctx.fillRect(random() * 2048, random() * 1024, 2, 2);
    }
  }
  const texture = new THREE.CanvasTexture(canvas);
  texture.colorSpace = THREE.SRGBColorSpace;
  texture.anisotropy = 4;
  return texture;
}

const DISH_ANGLE = 0.26; // angular radius of the dish on the sphere
const DISH_LATITUDE = 0.55; // radians north of the equator, facing +z

// Where the dish points, in the sphere's own frame.
const DISH_DIRECTION = new THREE.Vector3(0, Math.sin(DISH_LATITUDE), Math.cos(DISH_LATITUDE));

// An alpha map (in the sphere's texture coordinates) that cuts the dish's hole in the surface.
function dishHole(): THREE.CanvasTexture {
  const width = 512;
  const height = 256;
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d");
  if (ctx !== null) {
    const image = ctx.createImageData(width, height);
    const cosLimit = Math.cos(DISH_ANGLE);
    for (let py = 0; py < height; py++) {
      const theta = ((py + 0.5) / height) * Math.PI;
      for (let px = 0; px < width; px++) {
        const phi = ((px + 0.5) / width) * Math.PI * 2;
        // SphereGeometry's vertex direction for (phi, theta).
        const x = -Math.cos(phi) * Math.sin(theta);
        const y = Math.cos(theta);
        const z = Math.sin(phi) * Math.sin(theta);
        const inside =
          x * DISH_DIRECTION.x + y * DISH_DIRECTION.y + z * DISH_DIRECTION.z > cosLimit;
        const i = (py * width + px) * 4;
        const v = inside ? 0 : 255;
        image.data[i] = v;
        image.data[i + 1] = v;
        image.data[i + 2] = v;
        image.data[i + 3] = 255;
      }
    }
    ctx.putImageData(image, 0, 0);
  }
  return new THREE.CanvasTexture(canvas);
}

export function buildDeathStar(): THREE.Group {
  const station = new THREE.Group();
  const surface = new THREE.MeshStandardMaterial({
    map: plating(),
    alphaMap: dishHole(),
    alphaTest: 0.5,
    metalness: 0.35,
    roughness: 0.7,
  });
  const dark = new THREE.MeshStandardMaterial({ color: 0x3b4048, metalness: 0.4, roughness: 0.8 });
  const radius = 3;

  station.add(new THREE.Mesh(new THREE.SphereGeometry(radius, 128, 64), surface));

  const trench = new THREE.Mesh(new THREE.TorusGeometry(radius * 0.995, 0.06, 12, 160), dark);
  trench.rotation.x = Math.PI / 2;
  station.add(trench);

  // The dish: a shallow concave bowl sunk into the surface, with a focus point at its centre.
  const dishAngle = DISH_ANGLE;
  const dish = new THREE.Group();
  const bowl = new THREE.Mesh(
    new THREE.SphereGeometry(radius * 0.55, 64, 16, 0, Math.PI * 2, 0, 0.62),
    new THREE.MeshStandardMaterial({
      color: 0x6f7680,
      metalness: 0.4,
      roughness: 0.6,
      side: THREE.BackSide,
    }),
  );
  bowl.rotation.x = Math.PI; // open side outward
  bowl.position.y = radius * Math.cos(dishAngle) + radius * 0.55 * Math.cos(0.62) - 0.05;
  dish.add(bowl);
  const rim = new THREE.Mesh(
    new THREE.TorusGeometry(radius * Math.sin(dishAngle), 0.04, 8, 96),
    dark,
  );
  rim.rotation.x = Math.PI / 2;
  rim.position.y = radius * Math.cos(dishAngle);
  dish.add(rim);
  const focus = new THREE.Mesh(
    new THREE.SphereGeometry(0.07, 16, 16),
    new THREE.MeshBasicMaterial({ color: 0x7dff9a }),
  );
  focus.position.y = radius * Math.cos(dishAngle) - 0.2;
  dish.add(focus);
  // Built around +y; tilt it down to its latitude, facing +z, over the hole.
  dish.rotation.x = Math.PI / 2 - DISH_LATITUDE;
  station.add(dish);
  return station;
}
