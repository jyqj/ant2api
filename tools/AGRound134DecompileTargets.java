//@category Analysis
//Targeted decompilation for context-module handler/provider assembly

import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

public class AGRound134DecompileTargets extends GhidraScript {

    private static final String OUTPUT_FILE = "/tmp/ghidra_round134_new_handlers.txt";

    private static final String[] TARGETS = {
        "google3_third_party_jetski_language_server_context_module_context_module.NewContextModule",
        "google3_third_party_jetski_language_server_context_module_context_module.NewContextModuleFromWorkspace",
        "google3_third_party_jetski_language_server_context_module_change_event_change_event.NewActiveDocumentChangeHandler",
        "google3_third_party_jetski_language_server_context_module_change_event_change_event.NewOpenDocumentChangeHandler",
        "google3_third_party_jetski_language_server_context_module_change_event_change_event.NewActiveNodeChangeHandler",
        "google3_third_party_jetski_language_server_context_module_context_provider_context_provider.NewLocalDirectoryCodeContextItemProvider",
        "google3_third_party_jetski_language_server_context_module_change_event_change_event._ptr_ActiveDocumentChangeHandler_.UpdateContextModuleState",
        "google3_third_party_jetski_language_server_context_module_change_event_change_event._ptr_OpenDocumentChangeHandler_.UpdateContextModuleState",
        "google3_third_party_jetski_language_server_context_module_change_event_change_event._ptr_ActiveNodeChangeHandler_.UpdateContextModuleState",
    };

    private static final String[] KEYWORDS = {
        "NewActive",
        "NewOpenDocumentChangeHandler",
        "NewLocalDirectoryCodeContextItemProvider",
        "CodeContextItemProvider",
        "ChangeHandler"
    };

    @Override
    public void run() throws Exception {
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);

        FunctionManager fm = currentProgram.getFunctionManager();
        FunctionIterator iter = fm.getFunctions(true);
        List<Function> funcs = new ArrayList<>();
        Map<String, Function> exact = new LinkedHashMap<>();
        while (iter.hasNext() && !monitor.isCancelled()) {
            Function func = iter.next();
            funcs.add(func);
            exact.put(func.getName(true), func);
        }

        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        out.println("=== MATCHED FUNCTIONS ===");
        for (Function func : funcs) {
            String name = func.getName(true);
            for (String keyword : KEYWORDS) {
                if (name.contains(keyword)) {
                    out.println(func.getEntryPoint() + "\t" + name);
                    break;
                }
            }
        }

        out.println();
        out.println("=== TARGET DECOMPILATIONS ===");
        out.println();
        for (String target : TARGETS) {
            if (monitor.isCancelled()) {
                break;
            }
            out.println("------------------------------------------------------------");
            out.println("TARGET=" + target);
            Function func = exact.get(target);
            if (func == null) {
                for (Function candidate : funcs) {
                    if (candidate.getName(true).contains(target)) {
                        func = candidate;
                        break;
                    }
                }
            }
            if (func == null) {
                out.println("NOT FOUND");
                out.println();
                continue;
            }

            out.println("ADDR=" + func.getEntryPoint());
            out.println("SIZE=" + func.getBody().getNumAddresses());
            DecompileResults result = decomp.decompileFunction(func, 120, monitor);
            if (result.decompileCompleted() && result.getDecompiledFunction() != null) {
                out.println(result.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED]");
            }
            out.println();
            println("Decompiled: " + target);
        }

        out.close();
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
