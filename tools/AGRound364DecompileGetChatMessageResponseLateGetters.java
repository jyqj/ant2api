//@category Analysis
// Decompile late getters of GetChatMessageResponse.

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound364DecompileGetChatMessageResponseLateGetters extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round364_getchatmessage_response_late_getters.txt";
    private static final long[] TARGETS = {
        0x10090fca0L, // GetThinkingRedacted
        0x10090fcc0L, // GetLatency
        0x10090fce0L, // GetCitationMetadata
        0x10090fd00L, // GetSherlogLink
        0x10090fd20L, // GetTraceId
        0x10090fd40L, // GetStopMessage
        0x10090fd60L, // GetConsumedCredits
        0x10090fd90L, // GetResponseModel
        0x10090fdb0L  // GetProviderAssignedMessageId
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
