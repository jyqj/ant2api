//@category Analysis
//Decompile StreamGenerateContent and related helper constructors

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound153DecompileRequestIdHelpers extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round153_requestid_helpers.txt";
    private static final long[] TARGETS = {
        0x1014eb5a0L, // StreamGenerateContent
        0x1014ed970L, // GetImageGeneration
        0x1014e6850L, // getStreamingTextCompletion
        0x1014e5a40L, // GetChatMessage.func3
        0x1014eaf30L  // GetStreamingExternalChatCompletions.func1.4
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long addr : TARGETS) {
            Function f = fm.getFunctionAt(toAddr(addr));
            out.println("============================================================");
            out.println("ADDR=0x" + Long.toHexString(addr));
            out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
            if (f == null) continue;
            DecompileResults res = decomp.decompileFunction(f, 180, monitor);
            if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                out.println(res.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED]");
            }
            out.println();
        }
        out.close();
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
