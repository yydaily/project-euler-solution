class Solver {
    static final long MOD = 1000000007;

    static long power(long a, int n) {
        long result = 1;
        while (n > 0) {
            if ((n & 1) != 0) result = result*a%MOD;
            a = a*a%MOD;
            n >>= 1;
        }
        return result;
    }

    static long solve(int n) {
        long numerator = 0, denominator = 1;
        for (int k = 2; k <= n; k++) {
            long square = (long)k*k % MOD;
            long a = (MOD+1-square) % MOD;
            long term = a*(MOD+1-power(a,n)) % MOD;
            // Add term / square using a running common denominator.
            numerator = (numerator*square + denominator*term) % MOD;
            denominator = denominator*square % MOD;
        }
        return numerator*power(denominator, (int)(MOD-2)) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
