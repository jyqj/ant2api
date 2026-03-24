//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.symbol.*;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound231RefsCommandUsageBuild extends GhidraScript {
  public void run() throws Exception {
    long a=0x101811930L;
    FunctionManager fm=currentProgram.getFunctionManager();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round231_refs_command_usage_build.txt"))){
      Reference[] refs=getReferencesTo(toAddr(a));
      out.println("REFCOUNT="+refs.length);
      for(Reference r: refs){
        Function f=fm.getFunctionContaining(r.getFromAddress());
        out.println(r.getFromAddress()+" :: "+(f==null?"<none>":f.getName(true))+" :: "+r.getReferenceType());
      }
    }
    println("Wrote /tmp/ghidra_round231_refs_command_usage_build.txt");
  }
}
