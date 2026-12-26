// "Where customers collect" (docs/spec/busy-day.md, phase 7, "Pick up
// from"): the address a business's pickups are collected from, asked for by
// the card in the Taskiem chat (ChatAlerts.tsx) and by an order whose
// customer has been given none (ChatPageOrderCard.tsx). It starts from the
// shop page's address when there is one; saved, the customers with an order
// to collect who did not know where are told. The phone's is
// mobile/lib/chat/pickup_address.dart.
import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { get, put } from "../api";
import { Icon } from "../icons";
import { KitField, Sheet } from "../kit";
import { PICKUP_ADDRESS_API, pickupSaveWords, pickupSavedWords, type PickupAddress } from "../lib/orderPlaces";
import { toast } from "../toast";
import { ErrorBox, useAction } from "../ui";
import { VoiceTextarea } from "../voiceType";

export function PickupAddressSheet({ place, from, onClose, onDone }: { place?: string; from?: DOMRect; onClose: () => void; onDone: () => void }) {
  const [address, setAddress] = useState("");
  const [now, setNow] = useState<PickupAddress>();
  const [shut, setShut] = useState(false);
  const act = useAction();
  useEffect(() => {
    let live = true;
    get<PickupAddress>(`${PICKUP_ADDRESS_API}${place ? `?place=${encodeURIComponent(place)}` : ""}`).then(
      (r) => {
        if (!live) return;
        setNow(r);
        // Not over what was typed while it was read.
        setAddress((a) => a || r.address);
      },
      () => undefined, // nothing to start from: it is typed
    );
    return () => {
      live = false;
    };
  }, [place]);
  const save = () =>
    void act.run(async () => {
      const out = await put<{ told: number }>(PICKUP_ADDRESS_API, { address: address.trim(), ...(place ? { place_id: place } : {}) });
      toast(pickupSavedWords(out.told), "success");
      setShut(true);
      onDone();
    }, false);
  return (
    <Sheet
      title="Where customers collect"
      from={from}
      onClose={onClose}
      shut={shut}
      testid="pickup-address-sheet"
      footer={
        <button type="submit" form="pickup-address" className="tk-cta" disabled={act.busy || !address.trim()} data-testid="pickup-address-save">
          {act.busy ? "Saving…" : pickupSaveWords(now?.waiting ?? 0)}
        </button>
      }
    >
      <form
        id="pickup-address"
        className="tk-sheet-list tk-form-body"
        onSubmit={(e) => {
          e.preventDefault();
          save();
        }}
      >
        <KitField label="Address" hint={now?.from_shop_page && address === now.address ? "From your shop page. Change it if they collect somewhere else." : "Customers see this before they order."}>
          <VoiceTextarea rows={2} maxLength={300} value={address} onChange={(e) => setAddress(e.target.value)} data-testid="pickup-address" />
        </KitField>
        <ErrorBox error={act.error} />
        <Link to="/orders/settings" className="tk-row">
          <span className="tk-row-tile" aria-hidden="true">
            <Icon name="store" />
          </span>
          <span className="tk-row-words">
            <span className="tk-row-name">I have more than one place</span>
            <span className="tk-row-sub">Customers choose one</span>
          </span>
        </Link>
      </form>
    </Sheet>
  );
}
