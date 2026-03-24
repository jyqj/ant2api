//@category Analysis
// Decompile CompletionDelta and GetChatMessageResponse getters.

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound363DecompileDeltaResponseGetters extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round363_delta_response_getters.txt";
    private static final long[] TARGETS = {
        0x100739040L, // CompletionDelta.GetDeltaText
        0x100739060L, // CompletionDelta.GetDeltaRawGeneration
        0x100739080L, // CompletionDelta.GetDeltaTokens
        0x1007390a0L, // CompletionDelta.GetStopReason
        0x1007390c0L, // CompletionDelta.GetUsage
        0x1007390e0L, // CompletionDelta.GetDeltaToolCalls
        0x100739110L, // CompletionDelta.GetDeltaThinking
        0x100739130L, // CompletionDelta.GetDeltaSignature
        0x10090fb80L, // GetChatMessageResponse.GetDeltaText
        0x10090fba0L, // GetChatMessageResponse.GetDeltaTokens
        0x10090fbc0L, // GetChatMessageResponse.GetStopReason
        0x10090fbe0L, // GetChatMessageResponse.GetDeltaToolCalls
        0x10090fc10L, // GetChatMessageResponse.GetUsage
        0x10090fc30L, // GetChatMessageResponse.GetDeltaRawGeneration
        0x10090fc50L, // GetChatMessageResponse.GetDeltaThinking
        0x10090fc70L  // GetChatMessageResponse.GetDeltaSignature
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
                DecompileResults res = decomp.decompileFunction(f, 120, monitor);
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
