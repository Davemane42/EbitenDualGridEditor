export function resizeCanvas(canvas, width, height) {
  if (canvas.width !== width || canvas.height !== height) {
    canvas.width = width;
    canvas.height = height;
  }
}

export function prepareCanvas(canvas, context, background = null) {
  const dpr = window.devicePixelRatio || 1;
  const width = Math.max(1, canvas.clientWidth);
  const height = Math.max(1, canvas.clientHeight);
  resizeCanvas(canvas, Math.round(width * dpr), Math.round(height * dpr));
  context.setTransform(dpr, 0, 0, dpr, 0, 0);
  context.clearRect(0, 0, width, height);
  if (background) {
    context.fillStyle = background;
    context.fillRect(0, 0, width, height);
  }
  return { width, height, dpr };
}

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
    const context = this.context;
    const { width, height } = prepareCanvas(this.canvas, this.context, "#1f1f28");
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

export function attachCssPanZoom(surface, target = surface, onChange = () => {}) {
  let zoom = 1;
  let panX = 0;
  let panY = 0;

  target.style.transformOrigin = "center center";
  const apply = () => {
    target.style.transform = `translate(${panX}px, ${panY}px) scale(${zoom})`;
    onChange({ zoom, panX, panY });
  };
  const zoomAt = (factor, clientX, clientY) => {
    const rect = surface.getBoundingClientRect();
    const x = clientX - rect.left - rect.width / 2;
    const y = clientY - rect.top - rect.height / 2;
    const localX = (x - panX) / zoom;
    const localY = (y - panY) / zoom;
    zoom = Math.min(16, Math.max(0.25, zoom * factor));
    panX = x - localX * zoom;
    panY = y - localY * zoom;
  };

  attachWheelZoom(surface, zoomAt, apply);
  attachMiddleDrag(
    surface,
    {
      panBy(dx, dy) {
        panX += dx;
        panY += dy;
      },
    },
    apply,
  );

  attachTouchPanZoom(
    surface,
    {
      panBy(dx, dy) {
        panX += dx;
        panY += dy;
      },
      zoomAt,
    },
    apply,
  );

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
  attachWheelZoom(canvas, view.zoomAt.bind(view), onChange);
  attachMiddleDrag(canvas, view, onChange);
  attachTouchPanZoom(canvas, view, onChange);
}

function attachWheelZoom(surface, zoomAt, onChange) {
  surface.addEventListener(
    "wheel",
    (event) => {
      event.preventDefault();
      zoomAt(event.deltaY < 0 ? 1.15 : 1 / 1.15, event.clientX, event.clientY);
      onChange();
    },
    { passive: false },
  );
}

function attachMiddleDrag(surface, gestures, onChange) {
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
    gestures.panBy(event.clientX - lastX, event.clientY - lastY);
    lastX = event.clientX;
    lastY = event.clientY;
    onChange();
  });
  const endDrag = (event) => {
    if (!dragging || (event.type === "pointerup" && event.button !== 1)) {
      return;
    }
    dragging = false;
    if (event.type === "pointerup") {
      surface.releasePointerCapture(event.pointerId);
    }
  };
  surface.addEventListener("pointerup", endDrag);
  surface.addEventListener("pointercancel", endDrag);
  surface.addEventListener("lostpointercapture", endDrag);
}

function attachTouchPanZoom(surface, gestures, onChange) {
  const pointers = new Map();
  let startX = 0;
  let startY = 0;
  let pinchDistance = 0;
  let pinchCenter = null;
  let moved = false;
  let suppressClick = false;

  const updatePinch = () => {
    const [first, second] = [...pointers.values()];
    if (!first || !second) {
      pinchDistance = 0;
      pinchCenter = null;
      return;
    }
    pinchDistance = Math.hypot(second.x - first.x, second.y - first.y);
    pinchCenter = {
      x: (first.x + second.x) / 2,
      y: (first.y + second.y) / 2,
    };
  };

  surface.addEventListener("pointerdown", (event) => {
    if (event.pointerType !== "touch") {
      return;
    }
    pointers.set(event.pointerId, { x: event.clientX, y: event.clientY });
    surface.setPointerCapture(event.pointerId);
    if (pointers.size === 1) {
      startX = event.clientX;
      startY = event.clientY;
      moved = false;
      suppressClick = false;
    } else {
      moved = true;
      updatePinch();
    }
  });

  surface.addEventListener("pointermove", (event) => {
    if (event.pointerType !== "touch") {
      return;
    }
    const previous = pointers.get(event.pointerId);
    if (!previous) {
      return;
    }
    pointers.set(event.pointerId, { x: event.clientX, y: event.clientY });

    if (pointers.size === 1) {
      if (!moved && Math.hypot(event.clientX - startX, event.clientY - startY) < 6) {
        return;
      }
      moved = true;
      event.preventDefault();
      gestures.panBy(event.clientX - previous.x, event.clientY - previous.y);
      onChange();
      return;
    }

    const previousDistance = pinchDistance;
    const previousCenter = pinchCenter;
    updatePinch();
    if (!pinchCenter || !previousCenter) {
      return;
    }
    event.preventDefault();
    gestures.panBy(pinchCenter.x - previousCenter.x, pinchCenter.y - previousCenter.y);
    if (pinchDistance > 0 && previousDistance > 0) {
      gestures.zoomAt(pinchDistance / previousDistance, pinchCenter.x, pinchCenter.y);
    }
    onChange();
  });

  const endPointer = (event) => {
    if (event.pointerType !== "touch" || !pointers.has(event.pointerId)) {
      return;
    }
    pointers.delete(event.pointerId);
    suppressClick = moved;
    if (pointers.size === 1) {
      const [remaining] = pointers.values();
      startX = remaining.x;
      startY = remaining.y;
    }
    updatePinch();
  };
  surface.addEventListener("pointerup", endPointer);
  surface.addEventListener("pointercancel", endPointer);
  surface.addEventListener("lostpointercapture", endPointer);

  surface.addEventListener(
    "click",
    (event) => {
      if (!suppressClick) {
        return;
      }
      suppressClick = false;
      event.preventDefault();
      event.stopImmediatePropagation();
    },
    { capture: true },
  );
}

export function drawOriginMarker(context, x, y) {
  context.save();
  context.beginPath();
  context.arc(x, y, 4.5, 0, Math.PI * 2);
  context.moveTo(x - 8, y);
  context.lineTo(x + 8, y);
  context.moveTo(x, y - 8);
  context.lineTo(x, y + 8);
  context.strokeStyle = "#17171f";
  context.lineWidth = 3;
  context.stroke();
  context.strokeStyle = "#ffd166";
  context.lineWidth = 1.25;
  context.stroke();
  context.fillStyle = "#ffd166";
  context.beginPath();
  context.arc(x, y, 1.5, 0, Math.PI * 2);
  context.fill();
  context.restore();
}

export function drawImageGrid(context, transform, options) {
  drawGridLines(context, {
    x: transform.offsetX,
    y: transform.offsetY,
    width: transform.imageWidth,
    height: transform.imageHeight,
    ...options,
  });
}

function drawGridLines(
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
