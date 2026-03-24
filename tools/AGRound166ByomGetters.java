//@category Analysis
//Decompile small getters related to BYOM model / request fields

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.ArrayList;
import java.util.List;

public class AGRound166ByomGetters extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round166_byom_getters.txt";
    private static final String[] PATS = {
        "codeium_common_go_proto._ptr_CompletionsRequest_.GetModel",
        "codeium_common_go_proto._ptr_CompletionsRequest_.GetModelTag",
        "language_server_go_proto._ptr_GetCompletionsRequest_.GetModelName",
        "language_server_go_proto._ptr_GetCompletionsRequest_.GetRequestedModelId",
        "api_server_go_proto._ptr_GetStreamingModelAPITextCompletionRequest_.GetModel",
        "api_server_go_proto._ptr_GetStreamingModelAPITextCompletionRequest_.GetRequestType",
        "api_server_go_proto._ptr_GetStreamingModelAPITextCompletionRequest_.GetOverrideModelInfo",
        "api_server_go_proto._ptr_GetStreamingExternalChatCompletionsRequest_.GetCompletionsRequest",
        "api_server_go_proto._ptr_GetStreamingExternalChatCompletionsRequest_.GetModelId",
        "api_server_go_proto._ptr_GetStreamingExternalChatCompletionsRequest_.GetProviderSource",
        "model_config.GetModelInfoFromKeyWithFallback",
        "model_config.GetModelInfoFromKey"
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        List<Function> matches = new ArrayList<>();
        FunctionIterator it = fm.getFunctions(true);
        while (it.hasNext() && !monitor.isCancelled()) {
            Function f = it.next();
            String name = f.getName(true);
            for (String p : PATS) {
                if (name.contains(p)) {
                    matches.add(f);
                    break;
                }
            }
        }

        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        out.println("match_count=" + matches.size());
        for (Function f : matches) {
            out.println("FUNC=" + f.getName(true) + " @ " + f.getEntryPoint() + " size=" + f.getBody().getNumAddresses());
        }
        out.println("\n=== DECOMPILES ===");

        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        for (Function f : matches) {
            out.println("------------------------------------------------------------");
            out.println("FUNCTION=" + f.getName(true));
            out.println("ADDR=" + f.getEntryPoint());
            out.println("SIZE=" + f.getBody().getNumAddresses());
            DecompileResults res = decomp.decompileFunction(f, 120, monitor);
            if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                out.println(res.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED] " + res.getErrorMessage());
            }
            out.println();
        }
        decomp.dispose();
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
