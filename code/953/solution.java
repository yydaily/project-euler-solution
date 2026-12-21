class Solver {
    static final long MOD = 1000000007;
    static final int SIZE = 1 << 24;
    static boolean[] composite = new boolean[SIZE];
    static int[] primes = new int[700000];
    static int countPrimes;

    static long squares(long k) {
        return k*(k+1) % MOD * (2*k+1) % MOD * 166666668 % MOD;
    }

    static long visit(long n, int start, int mask) {
        long total = 0;
        if (mask != 0 && mask % 2 == 0) {
            for (int i = start; i < countPrimes; ++i) {
                long p = primes[i];
                if (p*p > n) break;
                int q = primes[i] ^ mask;
                if (q > p && !composite[q] && p*q <= n) {
                    long limit = (long)Math.sqrt(n / (p*q));
                    total += p*q % MOD * squares(limit) % MOD;
                }
            }
        }
        for (int i = start; i < countPrimes; ++i) {
            long p = primes[i];
            if (p > 50000 || p*p*p > n) break;
            total += p * visit(n/p, i+1, mask ^ primes[i]) % MOD;
        }
        return total % MOD;
    }

    static long solve(long n) {
        int root = (int)Math.sqrt(n);
        countPrimes = 0;
        for (int p = 2; p < SIZE; ++p) {
            if (composite[p]) continue;
            if (p <= root) primes[countPrimes++] = p;
            if ((long)p*p < SIZE)
                for (int j = p*p; j < SIZE; j += p) composite[j] = true;
        }
        return (squares(root) + visit(n, 0, 0)) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
