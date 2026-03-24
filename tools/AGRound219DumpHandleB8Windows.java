//@category Analysis
//Dump small disassembly windows around HandleCommandOrTab b8-related addresses
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound219DumpHandleB8Windows extends GhidraScript {
    private static final long[] TARGETS = {
        0x10189844cL,0x10189849cL,0x10189879cL,0x1018988ecL,0x101898de0L,0x101899058L,0x10189909cL
    };
    public void run() throws Exception {
        Listing listing=currentProgram.getListing();
        try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round219_handle_b8_windows.txt"))){
            for(long t: TARGETS){
                out.println("=== 0x"+Long.toHexString(t)+" ===");
                Instruction inst=listing.getInstructionAt(toAddr(t));
                if(inst==null) inst=listing.getInstructionContaining(toAddr(t));
                Instruction cur=inst;
                for(int i=0;i<12 && cur!=null;i++) cur=cur.getPrevious();
                for(int i=0;i<32 && cur!=null;i++){
                    out.println(cur.getAddress()+"\t"+cur.toString());
                    cur=cur.getNext();
                }
                out.println();
            }
        }
        println("Wrote /tmp/ghidra_round219_handle_b8_windows.txt");
    }
}
