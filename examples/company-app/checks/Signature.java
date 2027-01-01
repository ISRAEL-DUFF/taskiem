import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.MessageDigest;
import java.util.ArrayList;
import java.util.HexFormat;
import java.util.List;
import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;

final class Signature {
    /** header is Taskiem-Signature; body the exact bytes that came; now in seconds. */
    static boolean fromTaskiem(String header, byte[] body, String key, long now) throws GeneralSecurityException {
        String t = "";
        List<String> given = new ArrayList<>();
        for (String part : header.split(",")) {
            String[] kv = part.trim().split("=", 2);
            if (kv.length < 2) continue;
            if (kv[0].equals("t")) t = kv[1];
            if (kv[0].equals("v1")) given.add(kv[1]);
        }
        if (!t.matches("[0-9]{1,12}") || Math.abs(now - Long.parseLong(t)) > 300) return false;
        Mac mac = Mac.getInstance("HmacSHA256");
        mac.init(new SecretKeySpec(key.getBytes(StandardCharsets.UTF_8), "HmacSHA256"));
        mac.update((t + ".").getBytes(StandardCharsets.UTF_8));
        byte[] want = HexFormat.of().formatHex(mac.doFinal(body)).getBytes(StandardCharsets.UTF_8);
        for (String v : given) {
            if (MessageDigest.isEqual(want, v.getBytes(StandardCharsets.UTF_8))) return true;
        }
        return false;
    }
}
