class Solver {
    static final int BLOCK = 64;
    static class Node {
        long sum = 0, prefix = -(1L << 60), suffix = prefix, best = prefix;

        void merge(Node a, Node b) {
            sum = a.sum+b.sum;
            prefix = Math.max(a.prefix, a.sum+b.prefix);
            suffix = Math.max(b.suffix, b.sum+a.suffix);
            best = Math.max(Math.max(a.best, b.best), a.suffix+b.prefix);
        }

        void rebuild(long[] data, int start, int n) {
            sum = prefix = suffix = best = data[start];
            for (int i = start+1; i < n && i < start+BLOCK; ++i) {
                long x = data[i];
                sum += x;
                prefix = Math.max(prefix, sum);
                suffix = Math.max(x, suffix+x);
                best = Math.max(best, suffix);
            }
        }
    }

    static long solve(int n, int skip, int end) {
        int base = 1;
        while (base*BLOCK < n) base *= 2;
        long[] data = new long[n];
        Node[] tree = new Node[2*base];
        for (int i = 0; i < tree.length; ++i) tree[i] = new Node();
        int x = 0, y = 0, z = 1;
        long total = 0;
        for (int i = 0; i < end; ++i) {
            if (i == skip) {
                for (int j = 0; j < n; j += BLOCK)
                    tree[base+j/BLOCK].rebuild(data, j, n);
                for (int j = base-1; j > 0; --j) tree[j].merge(tree[2*j], tree[2*j+1]);
            }
            data[x] += 2*y-n+1;
            if (i >= skip) {
                int j = base+x/BLOCK;
                tree[j].rebuild(data, x/BLOCK*BLOCK, n);
                for (j /= 2; j > 0; j /= 2) tree[j].merge(tree[2*j], tree[2*j+1]);
                total += tree[1].best;
            }
            int next = (x+y+z)%n;
            x = z;
            z = (y+z+next)%n;
            y = next;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000003, 10000000, 10200000));
    }
}
