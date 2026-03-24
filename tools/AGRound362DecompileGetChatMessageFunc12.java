//@category Analysis
// Decompile GetChatMessage.func1/func2

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound362DecompileGetChatMessageFunc12 extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round362_getchatmessage_func12.txt";
    private static final long[] TARGETS = {
        0x1014e5d10L, // GetChatMessage.func1
        0x1014e5c40L  // GetChatMessage.func2
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (long t : TARGETS) {
                Function f = fm.getFunctionAt(toAddr(t));
                out.println("============================================================");
                out.println(String.format("TARGET=0x%x", t));
                out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
                if (f == null) continue;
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
