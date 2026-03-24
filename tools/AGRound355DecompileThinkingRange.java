//@category Analysis
// Decompile thinking-signature relevant functions

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound355DecompileThinkingRange extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round355_thinking_range.txt";
    private static final long[] TARGETS = {
        0x1014e7160L, // getStreamingTextCompletion-range1
        0x1014e5a40L  // GetChatMessage.func3
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (long t : TARGETS) {
                out.println("============================================================");
                out.println(String.format("TARGET=0x%x", t));
                Function f = fm.getFunctionAt(toAddr(t));
                if (f == null) {
                    out.println("[NO FUNCTION]");
                    continue;
                }
                out.println("FUNCTION=" + f.getName(true));
                out.println("SIZE=" + f.getBody().getNumAddresses());
                DecompileResults res = decomp.decompileFunction(f, 180, monitor);
                if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                    out.println(res.getDecompiledFunction().getC());
                } else {
                    out.println("[DECOMPILATION FAILED]");
                }
            }
        }
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
