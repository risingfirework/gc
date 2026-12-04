"use client";
import { Fragment } from "react";
import { InlineMath } from "react-katex";

// Data lama hasil impor sempat menyimpan perintah LaTeX dengan dua backslash
// (mis. "$\\frac{3}{4}$"). KaTeX membacanya sebagai pindah baris + teks "frac",
// bukan pecahan. Rapikan hanya pola perintah yang jelas agar data lama tetap tampil.
const LATEX_COMMANDS = /\\\\(?=(?:frac|dfrac|tfrac|sqrt|text|mathrm|mathbf|times|div|cdot|pm|mp|le|ge|ne|approx|pi|alpha|beta|gamma|theta|lambda|mu|sigma|omega|left|right|overline|vec|begin|end)\b)/g;

export default function RichText({content}:{content:string}) {
  return <>{content.split(/(\$[^$]+\$)/g).filter(Boolean).map((part,index)=><Fragment key={index}>{part.startsWith("$")&&part.endsWith("$")?<InlineMath math={part.slice(1,-1).replace(LATEX_COMMANDS,"\\")}/>:part}</Fragment>)}</>;
}
