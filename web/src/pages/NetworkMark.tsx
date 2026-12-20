// A phone network's mark (MTN, Airtel, Glo, 9mobile) wherever airtime and
// data are bought: a round mark in the network's colour with its short
// name. Its picture is /networks/<key>.png (web/public/networks/) when that
// file is there; until then, or when it is missing, the mark is drawn. The
// colours are the networks' own, kept in one place as CSS variables
// (--net-* in styles.css). Never an imitation of a network's logo.

import { useState } from "react";
import type { NetworkKey } from "../lib/billbuy";

/** Pictures asked for and not there: not asked again this visit. */
const missing = new Set<NetworkKey>();

const SHORT: Record<NetworkKey, string> = { mtn: "MTN", airtel: "Airtel", glo: "Glo", "9mobile": "9mobile" };

export function NetworkMark({ network, label, size = 44 }: { network: NetworkKey | null; label?: string; size?: number }) {
  const [gone, setGone] = useState(() => !network || missing.has(network));
  const words = label || (network ? SHORT[network] : "");
  const style = { width: size, height: size };
  if (network && !gone)
    return (
      <img
        className="net-mark"
        src={`/networks/${network}.png`}
        alt=""
        aria-hidden="true"
        style={style}
        onError={() => {
          missing.add(network);
          setGone(true);
        }}
      />
    );
  return (
    <span className="net-mark" data-network={network ?? "other"} aria-hidden="true" style={style}>
      <span>{words.length > 7 ? words.slice(0, 2) : words}</span>
    </span>
  );
}
