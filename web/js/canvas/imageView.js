export class ImageView {
  constructor(canvas, padding = 16) {
    this.canvas = canvas;
    const context = canvas.getContext("2d");
    if (!context) {
      throw new Error("Canvas 2D is unavailable");
    }
    this.context = context;
    this.padding = padding;
    this.image = null;
    this.zoom = 1;
    this.panX = 0;
    this.panY = 0;
    this.overlay = null;
    this.underlay = null;

    const redraw = () => this.draw();
    window.addEventListener("resize", redraw);
    if (typeof ResizeObserver !== "undefined") {
      new ResizeObserver(redraw).observe(canvas);
    }
  }

  setImage(image) {
    this.image = image;
    this.zoom = 1;
    this.panX = 0;
    this.panY = 0;
    this.draw();
  }

  clear() {
    this.setImage(null);
  }

  draw(overlay) {
    if (overlay !== undefined) {
      this.overlay = overlay;
    }
    this.render();
  }

  drawLayers(overlay, underlay) {
    this.overlay = overlay;
    this.underlay = underlay;
    this.render();
  }

  render() {
    const dpr = window.devicePixelRatio || 1;
    const width = Math.max(1, this.canvas.clientWidth);
    const height = Math.max(1, this.canvas.clientHeight);
    if (
      this.canvas.width !== Math.round(width * dpr) ||
      this.canvas.height !== Math.round(height * dpr)
    ) {
      this.canvas.width = Math.round(width * dpr);
      this.canvas.height = Math.round(height * dpr);
    }
    const context = this.context;
    context.setTransform(dpr, 0, 0, dpr, 0, 0);
    context.clearRect(0, 0, width, height);
    context.fillStyle = "#1f1f28";
    context.fillRect(0, 0, width, height);
    if (!this.image) {
      context.fillStyle = "#8d8d9b";
      context.font = "13px ui-sans-serif, system-ui, sans-serif";
      context.fillText("No image loaded", 14, 24);
      return;
    }
    const transform = this.transform();
    context.imageSmoothingEnabled = false;
    this.underlay?.(context, transform);
    context.drawImage(
      this.image,
      transform.offsetX,
      transform.offsetY,
      transform.imageWidth,
      transform.imageHeight,
    );
    this.overlay?.(context, transform);
  }

  transform() {
    const width = Math.max(1, this.canvas.clientWidth);
    const height = Math.max(1, this.canvas.clientHeight);
    if (!this.image) {
      return {
        scale: 1,
        offsetX: 0,
        offsetY: 0,
        width,
        height,
        imageWidth: 0,
        imageHeight: 0,
      };
    }
    const imageWidth = this.image.width;
    const imageHeight = this.image.height;
    const fit = Math.min(
      (width - this.padding * 2) / imageWidth,
      (height - this.padding * 2) / imageHeight,
    );
    const scale = Math.max(0.01, fit * this.zoom);
    const drawWidth = imageWidth * scale;
    const drawHeight = imageHeight * scale;
    return {
      scale,
      offsetX: (width - drawWidth) / 2 + this.panX,
      offsetY: (height - drawHeight) / 2 + this.panY,
      width,
      height,
      imageWidth: drawWidth,
      imageHeight: drawHeight,
    };
  }

  zoomAt(factor, clientX, clientY) {
    const transform = this.transform();
    const rect = this.canvas.getBoundingClientRect();
    const x = clientX - rect.left;
    const y = clientY - rect.top;
    const imageX = (x - transform.offsetX) / transform.scale;
    const imageY = (y - transform.offsetY) / transform.scale;
    this.zoom = Math.min(16, Math.max(0.25, this.zoom * factor));
    const next = this.transform();
    this.panX += x - (next.offsetX + imageX * next.scale);
    this.panY += y - (next.offsetY + imageY * next.scale);
  }

  panBy(dx, dy) {
    this.panX += dx;
    this.panY += dy;
  }

  resetView() {
    this.zoom = 1;
    this.panX = 0;
    this.panY = 0;
    this.draw();
  }

  toImagePoint(clientX, clientY) {
    if (!this.image) {
      return null;
    }
    const transform = this.transform();
    const rect = this.canvas.getBoundingClientRect();
    const x = (clientX - rect.left - transform.offsetX) / transform.scale;
    const y = (clientY - rect.top - transform.offsetY) / transform.scale;
    if (x < 0 || y < 0 || x >= this.image.width || y >= this.image.height) {
      return null;
    }
    return { x, y };
  }
}

export function attachCssPanZoom(surface, target = surface) {
  let zoom = 1;
  let panX = 0;
  let panY = 0;

  target.style.transformOrigin = "center center";
  const apply = () => {
    target.style.transform = `translate(${panX}px, ${panY}px) scale(${zoom})`;
  };

  surface.addEventListener(
    "wheel",
    (event) => {
      event.preventDefault();
      const factor = event.deltaY < 0 ? 1.15 : 1 / 1.15;
      zoom = Math.min(16, Math.max(0.25, zoom * factor));
      apply();
    },
    { passive: false },
  );

  let dragging = false;
  let lastX = 0;
  let lastY = 0;
  surface.addEventListener("pointerdown", (event) => {
    if (event.button !== 1) {
      return;
    }
    event.preventDefault();
    dragging = true;
    lastX = event.clientX;
    lastY = event.clientY;
    surface.setPointerCapture(event.pointerId);
  });
  surface.addEventListener("pointermove", (event) => {
    if (!dragging) {
      return;
    }
    panX += event.clientX - lastX;
    panY += event.clientY - lastY;
    lastX = event.clientX;
    lastY = event.clientY;
    apply();
  });
  surface.addEventListener("pointerup", (event) => {
    if (event.button === 1 && dragging) {
      dragging = false;
      surface.releasePointerCapture(event.pointerId);
    }
  });

  return {
    reset() {
      zoom = 1;
      panX = 0;
      panY = 0;
      apply();
    },
  };
}

export function attachPanZoom(view, onChange) {
  const canvas = view.canvas;
  canvas.addEventListener(
    "wheel",
    (event) => {
      event.preventDefault();
      view.zoomAt(event.deltaY < 0 ? 1.15 : 1 / 1.15, event.clientX, event.clientY);
      onChange();
    },
    { passive: false },
  );

  let dragging = false;
  let lastX = 0;
  let lastY = 0;
  canvas.addEventListener("pointerdown", (event) => {
    if (event.button !== 1) {
      return;
    }
    dragging = true;
    lastX = event.clientX;
    lastY = event.clientY;
    canvas.setPointerCapture(event.pointerId);
  });
  canvas.addEventListener("pointermove", (event) => {
    if (!dragging) {
      return;
    }
    view.panBy(event.clientX - lastX, event.clientY - lastY);
    lastX = event.clientX;
    lastY = event.clientY;
    onChange();
  });
  canvas.addEventListener("pointerup", (event) => {
    if (event.button === 1 && dragging) {
      dragging = false;
      canvas.releasePointerCapture(event.pointerId);
    }
  });
}

export function drawGridLines(
  context,
  {
    x,
    y,
    width,
    height,
    stepX,
    stepY,
    color = "rgba(120, 120, 140, 0.55)",
    lineWidth = 1,
  },
) {
  if (stepX <= 0 || stepY <= 0 || width <= 0 || height <= 0) {
    return;
  }
  const columns = Math.floor(width / stepX);
  const rows = Math.floor(height / stepY);
  context.save();
  context.strokeStyle = color;
  context.lineWidth = lineWidth;
  context.beginPath();
  for (let column = 0; column <= columns; column++) {
    const px = x + column * stepX;
    context.moveTo(px, y);
    context.lineTo(px, y + height);
  }
  for (let row = 0; row <= rows; row++) {
    const py = y + row * stepY;
    context.moveTo(x, py);
    context.lineTo(x + width, py);
  }
  context.stroke();
  context.restore();
}
