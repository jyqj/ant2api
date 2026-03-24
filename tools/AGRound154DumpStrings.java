//@category Analysis
//Dump bytes/strings at selected addresses

import ghidra.app.script.GhidraScript;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound154DumpStrings extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round154_strings.txt";
    private static final long[] TARGETS = {
        0x101f6dbe8L,
        0x101fe1882L,
        0x101fb3f31L,
        0x101fb3f3aL,
        0x101f5db41L,
        0x101f5db44L
    };

    private String dumpAscii(long addr, int n) throws Exception {
        StringBuilder hex = new StringBuilder();
        StringBuilder asc = new StringBuilder();
        for (int i = 0; i < n; i++) {
            int b = getByte(toAddr(addr + i)) & 0xff;
            if (i > 0) hex.append(' ');
            hex.append(String.format("%02x", b));
            asc.append((b >= 32 && b < 127) ? (char)b : '.');
        }
        return "hex=" + hex + "\nasc=" + asc;
    }

    @Override
    public void run() throws Exception {
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long t : TARGETS) {
            out.println("============================================================");
            out.println(String.format("TARGET=0x%x", t));
            out.println(dumpAscii(t, 32));
            out.println();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
