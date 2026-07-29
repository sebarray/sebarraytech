(function () {
  const MAX_BYTES = 15 * 1024 * 1024;
  const MAX_SIDE = 1600;
  const WEBP_QUALITY = 0.8;
  const ALLOWED_EXTENSIONS = [".jpg", ".jpeg", ".png", ".webp"];
  const ALLOWED_TYPES = ["image/jpeg", "image/png", "image/webp"];

  function formatBytes(bytes) {
    if (!Number.isFinite(bytes)) {
      return "0 KB";
    }
    if (bytes >= 1024 * 1024) {
      return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
    }
    return `${Math.max(1, Math.round(bytes / 1024))} KB`;
  }

  function extensionOf(name) {
    const dot = String(name || "").lastIndexOf(".");
    if (dot < 0) {
      return "";
    }
    return String(name).slice(dot).toLowerCase();
  }

  function detectType(buffer) {
    const bytes = new Uint8Array(buffer);
    if (bytes.length >= 3 && bytes[0] === 0xff && bytes[1] === 0xd8 && bytes[2] === 0xff) {
      return "image/jpeg";
    }
    if (
      bytes.length >= 8 &&
      bytes[0] === 0x89 &&
      bytes[1] === 0x50 &&
      bytes[2] === 0x4e &&
      bytes[3] === 0x47 &&
      bytes[4] === 0x0d &&
      bytes[5] === 0x0a &&
      bytes[6] === 0x1a &&
      bytes[7] === 0x0a
    ) {
      return "image/png";
    }
    if (
      bytes.length >= 12 &&
      String.fromCharCode(bytes[0], bytes[1], bytes[2], bytes[3]) === "RIFF" &&
      String.fromCharCode(bytes[8], bytes[9], bytes[10], bytes[11]) === "WEBP"
    ) {
      return "image/webp";
    }
    return "";
  }

  async function validateImageFile(file) {
    if (!file) {
      throw new Error("missing_file");
    }
    if (file.size <= 0 || file.size > MAX_BYTES) {
      throw new Error("image_too_large");
    }
    if (!ALLOWED_EXTENSIONS.includes(extensionOf(file.name))) {
      throw new Error("invalid_extension");
    }

    const header = await file.slice(0, 32).arrayBuffer();
    const detectedType = detectType(header);
    if (!ALLOWED_TYPES.includes(detectedType)) {
      throw new Error("invalid_image_type");
    }
    return detectedType;
  }

  async function readExifOrientation(file) {
    if (extensionOf(file.name) !== ".jpg" && extensionOf(file.name) !== ".jpeg") {
      return 1;
    }

    const buffer = await file.slice(0, Math.min(file.size, 128 * 1024)).arrayBuffer();
    const view = new DataView(buffer);
    if (view.byteLength < 4 || view.getUint16(0, false) !== 0xffd8) {
      return 1;
    }

    let offset = 2;
    while (offset + 4 < view.byteLength) {
      const marker = view.getUint16(offset, false);
      offset += 2;
      const length = view.getUint16(offset, false);
      offset += 2;

      if (marker === 0xffe1 && offset + length <= view.byteLength) {
        const exif = offset;
        if (readAscii(view, exif, 4) !== "Exif") {
          return 1;
        }

        const tiff = exif + 6;
        const littleEndian = view.getUint16(tiff, false) === 0x4949;
        const firstIFD = tiff + view.getUint32(tiff + 4, littleEndian);
        const entries = view.getUint16(firstIFD, littleEndian);

        for (let i = 0; i < entries; i += 1) {
          const entry = firstIFD + 2 + i * 12;
          if (entry + 12 > view.byteLength) {
            break;
          }
          if (view.getUint16(entry, littleEndian) === 0x0112) {
            return view.getUint16(entry + 8, littleEndian) || 1;
          }
        }
        return 1;
      }

      offset += length - 2;
    }

    return 1;
  }

  function readAscii(view, offset, length) {
    let value = "";
    for (let i = 0; i < length; i += 1) {
      value += String.fromCharCode(view.getUint8(offset + i));
    }
    return value;
  }

  function orientedSize(width, height, orientation) {
    if (orientation >= 5 && orientation <= 8) {
      return { width: height, height: width };
    }
    return { width, height };
  }

  function resizeToFit(width, height) {
    if (width <= MAX_SIDE && height <= MAX_SIDE) {
      return { width, height };
    }
    if (width >= height) {
      return { width: MAX_SIDE, height: Math.max(1, Math.round((height * MAX_SIDE) / width)) };
    }
    return { width: Math.max(1, Math.round((width * MAX_SIDE) / height)), height: MAX_SIDE };
  }

  function applyOrientation(ctx, orientation, width, height) {
    switch (orientation) {
      case 2:
        ctx.transform(-1, 0, 0, 1, width, 0);
        break;
      case 3:
        ctx.transform(-1, 0, 0, -1, width, height);
        break;
      case 4:
        ctx.transform(1, 0, 0, -1, 0, height);
        break;
      case 5:
        ctx.transform(0, 1, 1, 0, 0, 0);
        break;
      case 6:
        ctx.transform(0, 1, -1, 0, height, 0);
        break;
      case 7:
        ctx.transform(0, -1, -1, 0, height, width);
        break;
      case 8:
        ctx.transform(0, -1, 1, 0, 0, width);
        break;
      default:
        break;
    }
  }

  async function createBitmap(file) {
    if ("createImageBitmap" in window) {
      try {
        return await createImageBitmap(file, { imageOrientation: "none" });
      } catch (error) {
        return await createImageBitmap(file);
      }
    }

    return new Promise((resolve, reject) => {
      const img = new Image();
      const url = URL.createObjectURL(file);
      img.onload = () => {
        URL.revokeObjectURL(url);
        resolve(img);
      };
      img.onerror = () => {
        URL.revokeObjectURL(url);
        reject(new Error("image_decode_failed"));
      };
      img.src = url;
    });
  }

  function canvasToWebP(canvas) {
    return new Promise((resolve, reject) => {
      canvas.toBlob(
        (blob) => {
          if (!blob) {
            reject(new Error("webp_encode_failed"));
            return;
          }
          resolve(blob);
        },
        "image/webp",
        WEBP_QUALITY
      );
    });
  }

  async function processImageFile(file) {
    const detectedType = await validateImageFile(file);
    const orientation = await readExifOrientation(file);
    const bitmap = await createBitmap(file);
    const sourceWidth = bitmap.width || bitmap.naturalWidth;
    const sourceHeight = bitmap.height || bitmap.naturalHeight;
    const displaySize = orientedSize(sourceWidth, sourceHeight, orientation);
    const outputSize = resizeToFit(displaySize.width, displaySize.height);
    const rotates = orientation >= 5 && orientation <= 8;

    const canvas = document.createElement("canvas");
    canvas.width = outputSize.width;
    canvas.height = outputSize.height;

    const ctx = canvas.getContext("2d");
    if (!ctx) {
      throw new Error("canvas_unavailable");
    }

    ctx.imageSmoothingEnabled = true;
    ctx.imageSmoothingQuality = "high";
    applyOrientation(ctx, orientation, outputSize.width, outputSize.height);
    ctx.drawImage(
      bitmap,
      0,
      0,
      rotates ? outputSize.height : outputSize.width,
      rotates ? outputSize.width : outputSize.height
    );

    const blob = await canvasToWebP(canvas);
    if (bitmap.close) {
      bitmap.close();
    }

    return {
      blob,
      previewUrl: URL.createObjectURL(blob),
      originalName: file.name,
      originalSize: file.size,
      sourceContentType: detectedType,
      contentType: "image/webp",
      width: outputSize.width,
      height: outputSize.height,
      size: blob.size
    };
  }

  async function requestImageUpload(processed, presignEndpoint) {
    const response = await fetch(presignEndpoint, {
      method: "POST",
      headers: { "Content-Type": "application/json", ...(processed.authHeaders || {}) },
      body: JSON.stringify({
        original_name: processed.originalName,
        original_size_bytes: processed.originalSize,
        size_bytes: processed.size,
        width: processed.width,
        height: processed.height
      })
    }).catch(() => {
      throw new Error("presign_failed");
    });
    const data = await response.json().catch(() => ({}));
    if (!response.ok) {
      throw new Error(data.error || "presign_failed");
    }
    if (!data.upload_url || !data.upload || !data.upload.id) {
      throw new Error("presign_failed");
    }
    return data;
  }

  async function putBlob(uploadUrl, blob) {
    const response = await fetch(uploadUrl, {
      method: "PUT",
      mode: "cors",
      headers: { "Content-Type": "image/webp" },
      body: blob
    }).catch(() => {
      throw new Error("upload_failed");
    });
    if (!response.ok) {
      throw new Error("upload_failed");
    }
  }

  async function putBlobThroughAPI(uploadID, uploadEndpoint, blob, authHeaders) {
    const response = await fetch(uploadEndpoint(uploadID), {
      method: "PUT",
      headers: { ...(authHeaders || {}), "Content-Type": "image/webp" },
      body: blob
    }).catch(() => {
      throw new Error("upload_failed");
    });
    const data = await response.json().catch(() => ({}));
    if (!response.ok) {
      throw new Error(data.error || "upload_failed");
    }
    return data;
  }

  async function completeImageUpload(uploadID, completeEndpoint, authHeaders) {
    const response = await fetch(completeEndpoint(uploadID), {
      method: "POST",
      headers: { "Content-Type": "application/json", ...(authHeaders || {}) }
    }).catch(() => {
      throw new Error("complete_failed");
    });
    const data = await response.json().catch(() => ({}));
    if (!response.ok) {
      throw new Error(data.error || "complete_failed");
    }
    return data;
  }

  async function uploadProcessedImage(processed, options) {
    const withAuth = { ...processed, authHeaders: options.authHeaders || {} };
    const presigned = await requestImageUpload(withAuth, options.presignEndpoint);
    if (options.uploadEndpoint) {
      await putBlobThroughAPI(presigned.upload.id, options.uploadEndpoint, processed.blob, options.authHeaders);
    } else {
      await putBlob(presigned.upload_url, processed.blob);
    }
    return completeImageUpload(presigned.upload.id, options.completeEndpoint, options.authHeaders);
  }

  window.ImageUploadPipeline = {
    MAX_BYTES,
    MAX_SIDE,
    formatBytes,
    processImageFile,
    uploadProcessedImage
  };
})();
