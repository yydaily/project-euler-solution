class Solver {
    static final int[] primes = new int[200];
    static final int[][][] offsets = new int[200][][];
    static int used;

    static long visit(long first, long step, long count, int i) {
        int p = primes[i];
        long total = count*p;
        for (int offset : offsets[i][(int)(first%p)]) {
            if (offset >= count) break;
            long x = first + step*offset;
            if (count < p) {
                // At most one survivor at each offset.
                int j = i+1;
                while (j < used && x % primes[j] % 7 == 0) ++j;
                if (j == used) throw new AssertionError("prime table exhausted");
                total += primes[j]-p;
            } else {
                long size = (count-1-offset)/p + 1;
                total += visit(x, step*p, size, i+1) - p*size;
            }
        }
        return total;
    }

    static long solve(long limit) {
        used = 0;
        long bound = limit;
        for (int p = 2; p <= 200; ++p) {
            boolean prime = true;
            int step = 1;
            for (int i = 0; i < used; ++i) {
                int q = primes[i];
                if (p%q == 0) prime = false;
                step = step*q % p;
            }
            if (!prime) continue;
            primes[used++] = p;
            if (bound < 0) continue;
            int[][] rows = new int[p][(p+6)/7];
            for (int a = 0; a < p; ++a) {
                int count = 0;
                for (int j = 0; j < p; ++j)
                    if ((a+j*step)%p%7 == 0) rows[a][count++] = j;
            }
            offsets[used-1] = rows;
            bound = bound < p ? -1 : (bound+p-1)/p;
        }
        return visit(1, 1, limit, 0);
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000000L));
    }
}
