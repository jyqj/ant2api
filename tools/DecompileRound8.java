import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.address.Address;
import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import java.io.FileWriter;
import java.io.PrintWriter;

public class DecompileRound8 extends GhidraScript {
    @Override
    public void run() throws Exception {
        String outFile = "/tmp/ghidra_round8_decompiled.txt";
        PrintWriter pw = new PrintWriter(new FileWriter(outFile));
        
        String[] targets = {
            "0x1010f5b80",  // CsrfInterceptor.validateRequest
            "0x1010f55f0",  // CsrfInterceptor.WrapUnary
            "0x1010f5680",  // CsrfInterceptor.WrapUnary.func1
            "0x10165bef0",  // computeApiKeyFromMetadata
            "0x10165bfe0",  // SentryErrorInterceptor.uploadToSentryAndEncodeError
            "0x10165bd90",  // NewSentryErrorInterceptor
            "0x10165d120",  // validateInterceptor.WrapUnary
            "0x10165d1a0",  // validateInterceptor.WrapUnary.func1
            "0x10165d680",  // wireErrorInterceptor.WrapUnary
            "0x10165d710",  // wireErrorInterceptor.WrapUnary.func1
            "0x100a3a9e0",  // InitializeUnleash
            "0x100a3aa90",  // InitializeUnleash.func1
            "0x100a3a1c0",  // setContextFields
            "0x100a3a3c0",  // newUpdatingContextFieldState
            "0x100a3a510",  // runUpdateLoop
            "0x1010f5d10",  // requestIDInterceptor.WrapUnary
            "0x1010f5da0",  // requestIDInterceptor.WrapUnary.func1
            "0x1010f61b0",  // RequestIDFromContext
            "0x1010f6250",  // traceTaskInterceptor.WrapUnary
            "0x1010f62e0",  // traceTaskInterceptor.WrapUnary.func1
            "0x1014f9970",  // sendStreamRequest
            "0x1014f9a60",  // deserializeStreamResponse
            "0x10197b850",  // handleUnleashProxy
            "0x10197c580",  // Server.RecordAnalyticsEvent (implementation)
            "0x101997fb0",  // setUpHTTPServeMux.csrfProtectFileServer
            "0x10165ba90",  // LogErrorsServerInterceptor.WrapUnary
            "0x10165bb20",  // LogErrorsServerInterceptor.WrapUnary.func1
            "0x10165b650",  // LogErrorsServerInterceptor.logIfNotConnectError
        };
        
        String[] names = {
            "CsrfInterceptor.validateRequest",
            "CsrfInterceptor.WrapUnary",
            "CsrfInterceptor.WrapUnary.func1",
            "computeApiKeyFromMetadata",
            "SentryErrorInterceptor.uploadToSentryAndEncodeError",
            "NewSentryErrorInterceptor",
            "validateInterceptor.WrapUnary",
            "validateInterceptor.WrapUnary.func1",
            "wireErrorInterceptor.WrapUnary",
            "wireErrorInterceptor.WrapUnary.func1",
            "InitializeUnleash",
            "InitializeUnleash.func1",
            "setContextFields",
            "newUpdatingContextFieldState",
            "runUpdateLoop",
            "requestIDInterceptor.WrapUnary",
            "requestIDInterceptor.WrapUnary.func1",
            "RequestIDFromContext",
            "traceTaskInterceptor.WrapUnary",
            "traceTaskInterceptor.WrapUnary.func1",
            "sendStreamRequest",
            "deserializeStreamResponse",
            "handleUnleashProxy",
            "Server.RecordAnalyticsEvent",
            "setUpHTTPServeMux.csrfProtectFileServer",
            "LogErrorsServerInterceptor.WrapUnary",
            "LogErrorsServerInterceptor.WrapUnary.func1",
            "LogErrorsServerInterceptor.logIfNotConnectError",
        };
        
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        FunctionManager fm = currentProgram.getFunctionManager();
        
        pw.println("=== Antigravity Round 8 Ghidra Decompilation ===");
        pw.println("=== " + new java.util.Date() + " ===");
        pw.println();
        
        int success = 0;
        int fail = 0;
        
        for (int i = 0; i < targets.length; i++) {
            String addrStr = targets[i];
            String name = names[i];
            
            pw.println("============================================================");
            pw.println("Target: " + name);
            pw.println("Address: " + addrStr);
            pw.println("============================================================");
            
            try {
                Address addr = currentProgram.getAddressFactory().getAddress(addrStr);
                Function func = fm.getFunctionAt(addr);
                
                if (func == null) {
                    func = fm.getFunctionContaining(addr);
                }
                
                if (func == null) {
                    pw.println("ERROR: No function found at " + addrStr);
                    pw.println();
                    fail++;
                    continue;
                }
                
                pw.println("Function: " + func.getName());
                pw.println("Full Name: " + func.getName(true));
                pw.println("Size: " + func.getBody().getNumAddresses() + " bytes");
                pw.println("Entry: " + func.getEntryPoint());
                pw.println();
                
                DecompileResults results = decomp.decompileFunction(func, 120, monitor);
                
                if (results != null && results.decompileCompleted()) {
                    String code = results.getDecompiledFunction().getC();
                    pw.println(code);
                    success++;
                } else {
                    pw.println("ERROR: Decompilation failed");
                    if (results != null) {
                        pw.println("Message: " + results.getErrorMessage());
                    }
                    fail++;
                }
            } catch (Exception e) {
                pw.println("ERROR: " + e.getMessage());
                fail++;
            }
            
            pw.println();
            pw.println();
        }
        
        pw.println("============================================================");
        pw.println("SUMMARY: " + success + " succeeded, " + fail + " failed out of " + targets.length);
        pw.println("============================================================");
        
        pw.close();
        decomp.dispose();
        println("Round 8 decompilation complete: " + outFile);
        println("Success: " + success + ", Failed: " + fail);
    }
}
