import java.util.ArrayList;

class Solver {
    static final long mod = 1000000007;

    static class Block {
        long len, count, sum, squares;

        Block(long l, long c, long s, long q) {
            len = l;
            count = c;
            sum = s;
            squares = q;
        }
    }

    static Block join(Block a, Block b) {
        long x = a.len % mod;
        return new Block(a.len+b.len, (a.count+b.count) % mod,
                         (a.sum+b.sum+x*b.count) % mod,
                         (a.squares+b.squares+2*x*b.sum+x*x % mod*b.count) % mod);
    }

    static long solve() {
        long remaining = 10000000000000001L;
        ArrayList<Block> blocks = new ArrayList<>();
        blocks.add(new Block(1,0,0,0));
        blocks.add(new Block(2,1,1,1));
        blocks.add(new Block(4,2,4,10));
        while (blocks.get(blocks.size()-1).len < remaining) {
            int k = blocks.size();
            blocks.add(join(join(blocks.get(k-1),blocks.get(k-2)),blocks.get(k-3)));
        }
        Block result = new Block(0,0,0,0);
        for (int k = blocks.size()-1; k >= 0; --k) {
            Block b = blocks.get(k);
            if (b.len > remaining) continue;
            result = join(result,b);
            remaining -= b.len;
        }
        return result.squares;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
