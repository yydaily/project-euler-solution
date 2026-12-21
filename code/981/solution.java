class Solver {
    static final long MOD = 888888883;
    static long[] fact, inv;

    static long multinomial(int a, int b, int c) {
        return fact[a+b+c]*inv[a] % MOD * inv[b] % MOD * inv[c] % MOD;
    }

    static long solve(int limit) {
        int n = 3*limit*limit*limit;
        fact = new long[n+1];
        inv = new long[n+1];
        fact[0] = 1;
        for (int i = 1; i <= n; ++i) fact[i] = fact[i-1]*i % MOD;
        long x = fact[n], v = 1;
        for (long e = MOD-2; e > 0; e /= 2) {
            if (e%2 == 1) v = v*x % MOD;
            x = x*x % MOD;
        }
        inv[n] = v;
        for (int i = n; i > 0; --i) inv[i-1] = inv[i]*i % MOD;

        long sum = 0;
        for (int i = 0; i < limit; ++i) {
            for (int j = i%2; j < limit; j += 2) {
                for (int k = i%2; k < limit; k += 2) {
                    int a = i*i*i, b = j*j*j, c = k*k*k;
                    sum += multinomial(a,b,c);
                    // All even cubes are divisible by eight.
                    if (i%2 == 0) sum += multinomial(a/2,b/2,c/2);
                }
            }
        }
        return sum % MOD * ((MOD+1)/2) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(88));
    }
}
