class Solver {
    static long solve(int limit) {
        final int mod = 1000000007;
        int root = (int)Math.sqrt(limit);
        boolean[] composite = new boolean[root+1];
        int[] primes = new int[root+1];
        int count = 0;
        for (int p = 3; p <= root; p += 2) {
            if (composite[p]) continue;
            primes[count++] = p;
            for (int i = p*p; i <= root; i += 2*p) composite[i] = true;
        }

        int block = Math.max(32768, root);
        int[] factors = new int[block];
        byte[] omega = new byte[block];
        long[] c = new long[16];
        long n = (long)limit*limit;
        for (int lo = 1; lo <= limit; lo += 2*block) {
            int size = Math.min(block, (limit-lo)/2+1);
            java.util.Arrays.fill(factors, 0, size, 1);
            java.util.Arrays.fill(omega, 0, size, (byte)0);
            for (int t = 0; t < count; ++t) {
                int p = primes[t];
                for (int pass = 0; pass < 2; ++pass) {
                    int step = pass == 0 ? p : p*p;
                    int first = (lo+step-1)/step*step;
                    if (first%2 == 0) first += step;
                    for (int j = (first-lo)/2; j < size; j += step) {
                        if (pass == 0) {
                            factors[j] *= p;
                            ++omega[j];
                        } else {
                            factors[j] = 0;
                        }
                    }
                }
            }

            // Pair each odd squarefree d with 2*d. At most one large prime remains.
            for (int j = 0; j < size; ++j) {
                if (factors[j] == 0) continue;
                long d = lo+2*j;
                int k = omega[j] + (factors[j] < d ? 1 : 0);
                long q = n/(d*d);
                c[k] += q;
                c[k+1] += q/4;
            }
        }
        for (int j = 15; j > 0; --j) {
            int choose = 1;
            for (int i = j-1; i >= 0; --i) {
                choose = choose*(i+1)/(j-i);
                c[i] -= choose*c[j];
            }
        }
        long product = 1;
        for (long v : c)
            if (v > 0) product = product*(v%mod)%mod;
        return product;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
