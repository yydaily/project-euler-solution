class Solver {
    // Deterministic Miller-Rabin bases for the 32-bit candidates here.
    static boolean prime(long n) {
        if (n < 2 || n%2 == 0) return n == 2;
        long d = n-1;
        while (d%2 == 0) d /= 2;
        for (int base : new int[]{2, 7, 61}) {
            if (base%n == 0) continue;
            long x = 1, a = base;
            for (long e = d; e > 0; e >>= 1) {
                if ((e&1) != 0) x = x*a%n;
                a = a*a%n;
            }
            if (x == 1) continue;
            for (long e = d; e < (n-1)/2 && x != n-1; e *= 2) x = x*x%n;
            if (x != n-1) return false;
        }
        return true;
    }

    static int solve(int target) {
        final int limit = 3000000;
        boolean[] bad = new boolean[limit+1];
        int[] divisors = {1, 2, 4, 7, 11, 14, 22, 28, 44, 77, 154, 308};
        for (int i = 1; i <= limit; i++) {
            if (bad[i]) continue;
            for (int d : divisors) {
                int p = d*i+1;
                if (20010%p != 0 && prime(p)) {
                    for (int j = i; j <= limit; j += i) bad[j] = true;
                    break;
                }
            }
            if (!bad[i] && --target == 0) return 308*i;
        }
        throw new IllegalStateException("increase sieve bound");
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
