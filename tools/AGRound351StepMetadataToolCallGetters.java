//@category Analysis
// Decompile selected CortexStepMetadata getters around tool-call fields

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.List;

public class AGRound351StepMetadataToolCallGetters extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round351_stepmeta_toolcall_getters.txt";
    private static final String[] TARGETS = {
        "google3_third_party_jetski_cortex_pb_cortex_go_proto._ptr_CortexStepMetadata_.GetToolCall",
        "google3_third_party_jetski_cortex_pb_cortex_go_proto._ptr_CortexStepMetadata_.GetModifiedToolCall",
        "google3_third_party_jetski_cortex_pb_cortex_go_proto._ptr_CortexStepMetadata_.GetArgumentsOrder"
    };

    @Override
    public void run() throws Exception {
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (String target : TARGETS) {
                out.println("============================================================");
                out.println("TARGET=" + target);
                List<Function> funcs = getGlobalFunctions(target);
                if (funcs == null || funcs.isEmpty()) {
                    out.println("[NOT FOUND]");
                    continue;
                }
                Function f = funcs.get(0);
                out.println("ENTRY=" + f.getEntryPoint());
                DecompileResults res = decomp.decompileFunction(f, 60, monitor);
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
