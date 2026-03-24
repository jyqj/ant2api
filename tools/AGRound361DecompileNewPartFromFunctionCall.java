//@category Analysis
// Decompile newPartFromFunctionCall and request-side extra-part getters.

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound361DecompileNewPartFromFunctionCall extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round361_newpart_from_functioncall.txt";
    private static final long[] TARGETS = {
        0x1014e4f10L, // newPartFromFunctionCall
        0x1014c9ef0L, // ChatCompletionsRequest_ExtraPart.GetThought
        0x1014c9f10L  // ChatCompletionsRequest_ExtraPart.GetThoughtSignature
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
