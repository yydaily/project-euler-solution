class Solver {
    static final long MOD = 1020202009;

    static long inverse(long x) {
        long result = 1;
        for (long e = MOD-2; e > 0; e /= 2) {
            if (e%2 != 0) result = result*x % MOD;
            x = x*x % MOD;
        }
        return result;
    }

    static long solve(int n) {
        long fact = 1;
        for (int i = 2; i <= n; ++i) fact = fact*i % MOD;
        long[] inv = new long[n+1], coeff = new long[n/2+1];
        inv[n] = inverse(fact);
        for (int i = n; i > 0; --i) inv[i-1] = inv[i]*i % MOD;

        // Solve cos(x) F(x) = 1 + sin(x) for the required parity.
        coeff[0] = 1;
        for (int i = 1; i <= n/2; ++i) {
            long value = 0;
            if (n%2 != 0) value = i%2 == 0 ? inv[2*i+1] : -inv[2*i+1];
            // Eight pairs fit in a signed 64-bit accumulator.
            for (int j = 1; j < i; j += 2) {
                value += inv[2*j]*coeff[i-j] - inv[2*j+2]*coeff[i-j-1];
                if (j%16 == 15) value %= MOD;
            }
            if (i%2 != 0) value += inv[2*i];
            coeff[i] = (value%MOD+MOD)%MOD;
        }
        return fact*coeff[n/2] % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(24680));
    }
}
