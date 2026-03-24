//@category Analysis
// Dump strings referenced by type-like blob near 0x1079493b0

import ghidra.app.script.GhidraScript;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound343DumpStrings1079493b0 extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round343_strings_1079493b0.txt";
    private static final long[] ADDRS = {0x10212648dL, 0x1020bcb5dL, 0x1020337a3L};
    private static final int[] LENS = {0x2a, 0x19, 0xf};

    @Override
    public void run() throws Exception {
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (int i = 0; i < ADDRS.length; i++) {
                long a = ADDRS[i];
                int n = LENS[i];
                StringBuilder sb = new StringBuilder();
                for (int j = 0; j < n; j++) {
                    int b = getByte(toAddr(a + j)) & 0xff;
                    sb.append((b >= 32 && b < 127) ? (char) b : '.');
                }
                out.println(String.format("0x%x len=%d %s", a, n, sb.toString()));
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
