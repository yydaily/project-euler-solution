class Solver {
    static long pairs(long x) {
        int root = (int)Math.sqrt(x);
        long total = 0;
        for (int i = 1; i <= root; ++i) total += x/i;
        return 2*total-(long)root*root;
    }

    static long solve(long n) {
        int root = (int)Math.sqrt(n);
        int[] phi = new int[root+1];
        for (int i = 1; i <= root; ++i) phi[i] = i;
        for (int p = 2; p <= root; ++p) {
            if (phi[p] != p) continue;
            for (int i = p; i <= root; i += p) phi[i] -= phi[i]/p;
        }
        long total = 0, last = 0, count = 0;
        for (int d = 1; d <= root; ++d) {
            long x = n/((long)d*d);
            if (x != last) {
                last = x;
                count = pairs(x);
            }
            total += phi[d]*count;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000L));
    }
}
