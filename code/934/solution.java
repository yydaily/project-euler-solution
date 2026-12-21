class Solver {
    static final int[] primes = new int[200], jumps = new int[200];
    static int used;

    static long visit(long first, long step, long count, int i) {
        int p = primes[i];
        if (count < p) {
            long sum = 0;
            for (int k = 0; k < count; ++k) {
                long x = first + k*step;
                int j = i;
                while (j < used && x % primes[j] % 7 == 0) ++j;
                if (j == used) throw new AssertionError("prime table exhausted");
                sum += primes[j];
            }
            return sum;
        }

        // Only residue classes 0, 7, 14, ... survive to the next prime.
        long total = count*p;
        for (int r = 0; r < p; r += 7) {
            long offset = (r + p - first%p) * jumps[i] % p;
            long size = (count-1-offset)/p + 1;
            total += visit(first+step*offset, step*p, size, i+1) - p*size;
        }
        return total;
    }

    static long solve(long limit) {
        used = 0;
        for (int p = 2; p <= 200; ++p) {
            boolean prime = true;
            int step = 1;
            for (int i = 0; i < used; ++i) {
                int q = primes[i];
                if (p%q == 0) prime = false;
                step = step*q % p;
            }
            if (!prime) continue;
            int inv = 1;
            while (step*inv % p != 1) ++inv;
            primes[used] = p;
            jumps[used++] = inv;
        }
        return visit(1, 1, limit, 0);
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000000L));
    }
}
