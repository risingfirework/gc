"use client";

import { useEffect } from "react";
import { api } from "@/services/api";

const FAVICON_SIZE = 64;
const ICON_SELECTOR = "link[rel='icon'], link[rel='shortcut icon'], link[rel='apple-touch-icon'], link[rel='apple-touch-icon-precomposed'], link[rel='mask-icon']";

function removeFavicons() {
  document.querySelectorAll<HTMLLinkElement>(ICON_SELECTOR).forEach((link) => link.remove());
}

function installFavicon(href: string, type: string) {
  removeFavicons();
  const icon = document.createElement("link");
  icon.setAttribute("rel", "icon");
  icon.setAttribute("type", type);
  icon.setAttribute("sizes", `${FAVICON_SIZE}x${FAVICON_SIZE}`);
  icon.setAttribute("href", href);
  document.head.appendChild(icon);
  const apple = document.createElement("link");
  apple.setAttribute("rel", "apple-touch-icon");
  apple.setAttribute("href", href);
  document.head.appendChild(apple);
}

async function rasterizeFavicon(dataURL: string): Promise<{ href: string; type: string }> {
  try {
    const image = new Image();
    const loaded = new Promise<void>((resolve, reject) => {
      image.onload = () => resolve();
      image.onerror = () => reject(new Error("favicon tidak dapat dibaca"));
    });
    image.src = dataURL;
    await loaded;

    const sourceWidth = image.naturalWidth || FAVICON_SIZE;
    const sourceHeight = image.naturalHeight || FAVICON_SIZE;
    const scale = Math.min(FAVICON_SIZE / sourceWidth, FAVICON_SIZE / sourceHeight);
    const width = sourceWidth * scale;
    const height = sourceHeight * scale;
    const canvas = document.createElement("canvas");
    canvas.width = FAVICON_SIZE;
    canvas.height = FAVICON_SIZE;
    const context = canvas.getContext("2d");
    if (!context) return { href: dataURL, type: "image/png" };
    context.clearRect(0, 0, FAVICON_SIZE, FAVICON_SIZE);
    context.drawImage(image, (FAVICON_SIZE - width) / 2, (FAVICON_SIZE - height) / 2, width, height);
    return { href: canvas.toDataURL("image/png"), type: "image/png" };
  } catch {
    const mime = /^data:([^;,]+)/.exec(dataURL)?.[1] ?? "image/png";
    return { href: dataURL, type: mime };
  }
}

export default function TitleSync() {
  useEffect(() => {
    let active = true;
    api.siteSettings().then(async (settings) => {
      if (!active) return;
      if (settings.platform_name) document.title = settings.platform_name;
      if (!settings.favicon_data_url) {
        removeFavicons();
        return;
      }
      const favicon = await rasterizeFavicon(settings.favicon_data_url);
      if (active) installFavicon(favicon.href, favicon.type);
    }).catch(() => undefined);
    return () => { active = false; };
  }, []);
  return null;
}
