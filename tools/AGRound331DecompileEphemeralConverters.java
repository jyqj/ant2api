//@category Analysis
// Decompile chat converter targets related to ephemeral/system handling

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

public class AGRound331DecompileEphemeralConverters extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round331_ephemeral_converters.txt";
    private static final String[] TARGETS = {
        "google3_third_party_jetski_cortex_chatconverters_chatconverters._ptr_TrajectoryChatJudgeConverter_.StepToJudgeString",
        "google3_third_party_jetski_cortex_chatconverters_chatconverters.NewEphemeralMessageStringConverter",
        "google3_third_party_jetski_cortex_chatconverters_chatconverters.NewSystemMessageStringConverter",
        "google3_third_party_jetski_cortex_chatconverters_chatconverters._ptr_EphemeralMessageStringConverter_.ToOutputString",
        "google3_third_party_jetski_cortex_chatconverters_chatconverters._ptr_SystemMessageStringConverter_.ToOutputString",
        "google3_third_party_jetski_cortex_chatconverters_chatconverters._ptr_ConversationHistoryStringConverter_.ToOutputString",
        "google3_third_party_jetski_cortex_chatconverters_chatconverters._ptr_KnowledgeArtifactsStringConverter_.ToOutputString"
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        List<Function> matches = new ArrayList<>();

        FunctionIterator iter = fm.getFunctions(true);
        while (iter.hasNext() && !monitor.isCancelled()) {
            Function func = iter.next();
            String name = func.getName(true);
            for (String target : TARGETS) {
                if (name.equals(target)) {
                    matches.add(func);
                    break;
                }
            }
        }

        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (String target : TARGETS) {
            Function found = null;
            for (Function func : matches) {
                if (func.getName(true).equals(target)) {
                    found = func;
                    break;
                }
            }
            out.println("============================================================");
            out.println("TARGET=" + target);
            if (found == null) {
                out.println("[NOT FOUND]");
                out.println();
                continue;
            }
            out.println("ENTRY=" + found.getEntryPoint());
            out.println("SIZE=" + found.getBody().getNumAddresses());
            DecompileResults res = decomp.decompileFunction(found, 120, monitor);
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
