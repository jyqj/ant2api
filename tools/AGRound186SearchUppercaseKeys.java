//@category Analysis
//Search memory for selected uppercase tokens

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.mem.Memory;
import ghidra.program.model.mem.MemoryBlock;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.nio.charset.StandardCharsets;

public class AGRound186SearchUppercaseKeys extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round186_uppercase_keys.txt";
    private static final String[] NEEDLES = {
        "PROVIDER_SOURCE_COMMAND_GENERATE",
        "PROVIDER_SOURCE_COMMAND_TERMINAL",
        "PROVIDER_SOURCE_AGENT_CODE_TRACKER",
        "PROVIDER_SOURCE_TAB",
        "PROVIDER_SOURCE_TAB_JUMP",
        "PROVIDER_SOURCE_SUPERCOMPLETE",
        "PROVIDER_SOURCE_CASCADE"
    };
    @Override
    public void run() throws Exception {
        Memory mem = currentProgram.getMemory();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (String n : NEEDLES) {
            byte[] needle = n.getBytes(StandardCharsets.UTF_8);
            out.println("=== " + n + " ===");
            for (MemoryBlock block : mem.getBlocks()) {
                if (!block.isInitialized() || !block.isRead()) continue;
                Address hit = mem.findBytes(block.getStart(), block.getEnd(), needle, null, true, monitor);
                if (hit != null) out.println(hit + " block=" + block.getName());
            }
            out.println();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
