#@category Analysis
from ghidra.app.decompiler import DecompInterface
from ghidra.util.task import ConsoleTaskMonitor

TARGETS = [
    'google3_third_party_jetski_language_server_context_module_context_module.NewContextModule',
    'google3_third_party_jetski_language_server_context_module_context_module.NewContextModuleFromWorkspace',
    'google3_third_party_jetski_language_server_context_module_change_event_change_event.NewActiveDocumentChangeHandler',
    'google3_third_party_jetski_language_server_context_module_change_event_change_event.NewOpenDocumentChangeHandler',
    'google3_third_party_jetski_language_server_context_module_change_event_change_event.NewActiveNodeChangeHandler',
    'google3_third_party_jetski_language_server_context_module_context_provider_context_provider.NewLocalDirectoryCodeContextItemProvider',
    'google3_third_party_jetski_language_server_context_module_change_event_change_event._ptr_ActiveDocumentChangeHandler_.UpdateContextModuleState',
    'google3_third_party_jetski_language_server_context_module_change_event_change_event._ptr_OpenDocumentChangeHandler_.UpdateContextModuleState',
    'google3_third_party_jetski_language_server_context_module_change_event_change_event._ptr_ActiveNodeChangeHandler_.UpdateContextModuleState',
]
KEYWORDS = [
    'NewActive', 'NewOpenDocumentChangeHandler', 'NewLocalDirectoryCodeContextItemProvider',
    'CodeContextItemProvider', 'ChangeHandler'
]
OUT = '/tmp/ghidra_round134_new_handlers.txt'

fm = currentProgram.getFunctionManager()
monitor = ConsoleTaskMonitor()
di = DecompInterface()
di.openProgram(currentProgram)

funcs = list(fm.getFunctions(True))
name_map = {f.getName(True): f for f in funcs}

with open(OUT, 'w') as out:
    out.write('=== MATCHED FUNCTIONS ===\n')
    for f in funcs:
        name = f.getName(True)
        if any(k in name for k in KEYWORDS):
            out.write('%s\t%s\n' % (f.getEntryPoint(), name))
    out.write('\n=== TARGET DECOMPILATIONS ===\n\n')
    for target in TARGETS:
        out.write('------------------------------------------------------------\n')
        out.write('TARGET=%s\n' % target)
        func = name_map.get(target)
        if func is None:
            # fallback contains match
            cand = None
            for f in funcs:
                if target in f.getName(True):
                    cand = f
                    break
            func = cand
        if func is None:
            out.write('NOT FOUND\n\n')
            continue
        out.write('ADDR=%s\n' % func.getEntryPoint())
        out.write('SIZE=%s\n' % func.getBody().getNumAddresses())
        res = di.decompileFunction(func, 120, monitor)
        if res.decompileCompleted() and res.getDecompiledFunction():
            out.write(res.getDecompiledFunction().getC())
            out.write('\n\n')
        else:
            out.write('[DECOMPILATION FAILED]\n\n')
print('WROTE', OUT)
