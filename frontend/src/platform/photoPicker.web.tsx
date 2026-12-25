import { useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { Button } from "../components/ui";
import { colors } from "../theme";

const width = 1200;
const height = 1600;

function CropPhoto({ image, done }: {
  image: HTMLImageElement;
  done: (canvas: HTMLCanvasElement | null) => void;
}) {
  const [zoom, setZoom] = useState(1);
  const [offset, setOffset] = useState({ x: 0, y: 0 });
  const drag = useRef<{ x: number; y: number } | null>(null);
  const scale = Math.max(width / image.naturalWidth, height / image.naturalHeight) * zoom;
  const w = image.naturalWidth * scale;
  const h = image.naturalHeight * scale;
  const left = (width - w) / 2 + offset.x;
  const top = (height - h) / 2 + offset.y;
  function move(dx: number, dy: number) {
    const limitX = (w - width) / 2;
    const limitY = (h - height) / 2;
    setOffset((p) => ({
      x: Math.max(-limitX, Math.min(p.x + dx, limitX)),
      y: Math.max(-limitY, Math.min(p.y + dy, limitY)),
    }));
  }
  function save() {
    const canvas = document.createElement("canvas");
    canvas.width = width;
    canvas.height = height;
    const context = canvas.getContext("2d")!;
    context.drawImage(image, left, top, w, h);
    done(canvas);
  }
  return (
    <div style={{ display: "grid", gap: 16, font: "16px system-ui" }}>
      <div style={{ fontSize: 22 }}>Crop photo</div>
      <div
        tabIndex={0}
        aria-label="Drag or use arrow keys to position your photo"
        style={{
          overflow: "hidden", aspectRatio: "3 / 4", width: "min(76vw, 37vh, 320px)",
          position: "relative", touchAction: "none", cursor: "move", borderRadius: 12,
        }}
        onPointerDown={(event) => {
          event.currentTarget.setPointerCapture(event.pointerId);
          drag.current = { x: event.clientX, y: event.clientY };
        }}
        onLostPointerCapture={() => { drag.current = null; }}
        onPointerMove={(event) => {
          if (!drag.current) return;
          const ratio = width / event.currentTarget.getBoundingClientRect().width;
          move((event.clientX - drag.current.x) * ratio, (event.clientY - drag.current.y) * ratio);
          drag.current = { x: event.clientX, y: event.clientY };
        }}
        onKeyDown={(event) => {
          if (event.key === "ArrowLeft") move(-24, 0);
          else if (event.key === "ArrowRight") move(24, 0);
          else if (event.key === "ArrowUp") move(0, -24);
          else if (event.key === "ArrowDown") move(0, 24);
          else return;
          event.preventDefault();
        }}
      >
        <img alt="" draggable={false} src={image.src} style={{
          position: "absolute", pointerEvents: "none", width: w / width * 100 + "%",
          left: left / width * 100 + "%", top: top / height * 100 + "%",
        }} />
      </div>
      <label style={{ display: "flex", gap: 12 }}>
        Zoom
        <input type="range" min={1} max={3} step={0.01} value={zoom}
          style={{ flex: 1, accentColor: colors.primary }}
          onChange={(event) => {
            const next = event.target.valueAsNumber;
            const x = Math.max(0, (w * next / zoom - width) / 2);
            const y = Math.max(0, (h * next / zoom - height) / 2);
            setOffset({ x: Math.max(-x, Math.min(offset.x, x)), y: Math.max(-y, Math.min(offset.y, y)) });
            setZoom(next);
          }}
        />
      </label>
      <Button title="Use photo" onPress={save} />
      <Button title="Cancel" onPress={() => done(null)} variant="text" />
    </div>
  );
}

function crop(image: HTMLImageElement) {
  return new Promise<HTMLCanvasElement | null>((resolve) => {
    const dialog = document.createElement("dialog");
    dialog.setAttribute("aria-label", "Crop photo");
    Object.assign(dialog.style, {
      background: colors.background, color: colors.ink, border: "none",
      padding: "20px", borderRadius: "24px",
    });
    document.body.append(dialog);
    const root = createRoot(dialog);
    const done = (canvas: HTMLCanvasElement | null) => {
      dialog.close();
      root.unmount();
      dialog.remove();
      resolve(canvas);
    };
    dialog.oncancel = () => done(null);
    root.render(<CropPhoto image={image} done={done} />);
    dialog.showModal();
  });
}

export async function pickPhoto(): Promise<FormData | null> {
  const file = await new Promise<File | null>((resolve) => {
    const input = document.createElement("input");
    input.type = "file";
    input.accept = "image/*";
    input.oncancel = () => resolve(null);
    input.onchange = () => resolve(input.files?.[0] ?? null);
    input.click();
  });
  if (!file) return null;
  const image = new window.Image();
  image.src = URL.createObjectURL(file);
  try {
    await image.decode();
    const canvas = await crop(image);
    if (!canvas) return null;
    const photo = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, "image/jpeg", 0.8));
    if (!photo) throw new Error("Could not prepare this photo.");
    const form = new FormData();
    form.append("photo", photo, "profile.jpg");
    return form;
  } finally {
    URL.revokeObjectURL(image.src);
  }
}
