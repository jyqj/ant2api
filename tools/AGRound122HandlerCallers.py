#@category Analysis
from ghidra.app.decompiler import DecompInterface

TARGETS = [
    (0x101519f20, 'ActiveDocument.RegisterContextProviders'),
    (0x10151a250, 'CursorPosition.RegisterContextProviders'),
    (0x10151a360, 'OpenDocument.RegisterContextProviders'),
    (0x10151a140, 'ChatMessageReceived.RegisterContextProviders'),
    (0x10151a030, 'ActiveNode.RegisterContextProviders'),
    (0x101517970, 'ActiveDocument.UpdateContextModuleState'),
    (0x1015190d0, 'CursorPosition.UpdateContextModuleState'),
    (0x101519700, 'OpenDocument.UpdateContextModuleState'),
    (0x101518cf0, 'ChatMessageReceived.UpdateContextModuleState'),
    (0x101517bc0, 'ActiveNode.UpdateContextModuleState'),
]
OUT = '/tmp/ghidra_round122_handler_callers.txt'

fm = currentProgram.getFunctionManager()
refman = currentProgram.getReferenceManager()
symtab = currentProgram.getSymbolTable()
listing = currentProgram.getListing()

decomp = DecompInterface()
decomp.openProgram(currentProgram)


def sym_name(addr):
    syms = list(symtab.getSymbols(addr))
    if syms:
        return ', '.join([s.getName(True) for s in syms[:6]])
    return '<no-symbol>'


def decompile_func(func):
    try:
        result = decomp.decompileFunction(func, 120, monitor)
        if result.decompileCompleted():
            return result.getDecompiledFunction().getC()
        return '[DECOMPILATION FAILED: %s]' % result.getErrorMessage()
    except Exception as e:
        return '[DECOMPILATION EXCEPTION: %s]' % e

with open(OUT, 'w') as f:
    for value, label in TARGETS:
        addr = toAddr(value)
        f.write('===== %s @ 0x%x =====\n' % (label, value))
        f.write('symbol: %s\n' % sym_name(addr))
        refs = list(refman.getReferencesTo(addr))
        f.write('ref_count: %d\n' % len(refs))
        callers = []
        seen = set()
        for ref in refs:
            from_addr = ref.getFromAddress()
            func = fm.getFunctionContaining(from_addr)
            ins = listing.getInstructionAt(from_addr)
            if func is None:
                f.write('REF %s :: <no-func> :: %s :: %s\n' % (from_addr, ref.getReferenceType(), ins if ins else '<no-ins>'))
                continue
            f.write('REF %s :: %s :: %s :: %s\n' % (from_addr, func.getName(True), ref.getReferenceType(), ins if ins else '<no-ins>'))
            key = str(func.getEntryPoint())
            if key not in seen and func.getEntryPoint() != addr:
                seen.add(key)
                callers.append(func)
        callers.sort(key=lambda func: str(func.getEntryPoint()))
        for func in callers:
            size = func.getBody().getNumAddresses()
            f.write('\n--- CALLER %s @ %s size=%d ---\n' % (func.getName(True), func.getEntryPoint(), size))
            if size > 8000:
                f.write('[SKIP LARGE FUNCTION]\n')
                continue
            f.write(decompile_func(func))
            f.write('\n')
        f.write('\n\n')

print('wrote ' + OUT)
