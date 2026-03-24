//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound253ScanContextModuleWrites48 extends GhidraScript {
  public void run() throws Exception {
    FunctionManager fm=currentProgram.getFunctionManager();
    Listing l=currentProgram.getListing();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round253_contextmodule_writes48.txt"))){
      FunctionIterator it=fm.getFunctions(true);
      while(it.hasNext()){
        Function f=it.next();
        String n=f.getName(true).toLowerCase();
        if(!(n.contains("context_module") || n.contains("change_event") || n.contains("shared_shared"))) continue;
        Instruction inst=l.getInstructionAt(f.getEntryPoint());
        boolean header=false;
        while(inst!=null && f.getBody().contains(inst.getAddress())){
          String s=inst.toString().toLowerCase();
          boolean off=s.contains("#0x48") || s.contains("#48]");
          boolean write=s.startsWith("str ")||s.startsWith("strb ")||s.startsWith("stur ")||s.startsWith("stp ");
          if(off && write){
            if(!header){ out.println("FUNC="+f.getName(true)+" @ "+f.getEntryPoint()); header=true; }
            out.println(inst.getAddress()+"\t"+inst.toString());
          }
          inst=inst.getNext();
        }
      }
    }
    println("Wrote /tmp/ghidra_round253_contextmodule_writes48.txt");
  }
}
