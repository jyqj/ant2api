//@category Analysis
//Search memory for PROVIDER_SOURCE_ strings and nearby printable context

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.address.AddressSetView;
import ghidra.program.model.mem.Memory;
import ghidra.program.model.mem.MemoryBlock;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.nio.charset.StandardCharsets;

public class AGRound185SearchProviderSourceStrings extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round185_provider_source_strings.txt";
    private static final byte[] NEEDLE = "PROVIDER_SOURCE_".getBytes(StandardCharsets.UTF_8);

    private static boolean printable(byte b) {
        int c = b & 0xff;
        return c == 9 || c == 10 || c == 13 || (c >= 32 && c < 127);
    }

    @Override
    public void run() throws Exception {
        Memory mem = currentProgram.getMemory();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (MemoryBlock block : mem.getBlocks()) {
            if (!block.isInitialized() || !block.isRead()) continue;
            Address start = block.getStart();
            Address end = block.getEnd();
            Address cur = start;
            while (cur != null && cur.compareTo(end) <= 0) {
                Address hit = mem.findBytes(cur, end, NEEDLE, null, true, monitor);
                if (hit == null) break;
                long off = hit.getOffset();
                long from = Math.max(block.getStart().getOffset(), off - 128);
                long to = Math.min(block.getEnd().getOffset(), off + 512);
                byte[] buf = new byte[(int)(to - from + 1)];
                mem.getBytes(toAddr(from), buf);
                StringBuilder sb = new StringBuilder();
                for (byte b : buf) sb.append(printable(b) ? (char)(b & 0xff) : '.');
                out.println("HIT=" + hit + " BLOCK=" + block.getName());
                out.println(sb.toString());
                out.println();
                cur = hit.add(NEEDLE.length);
            }
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
