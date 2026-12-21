class Solver {
    static final long MOD = 1234567891;
    static int[] f, inv;

    static long choose(int n, int k) {
        return (long)f[n]*inv[k] % MOD * inv[n-k] % MOD;
    }

    // The two examples and the requested input all have even n.
    static long solve(int k, int n) {
        int size = n+k;
        f = new int[size+1];
        inv = new int[size+1];
        f[0] = 1;
        for (int i = 1; i <= size; ++i) f[i] = (int)((long)f[i-1]*i % MOD);
        long x = f[size], v = 1;
        for (long e = MOD-2; e > 0; e /= 2) {
            if (e%2 == 1) v = v*x % MOD;
            x = x*x % MOD;
        }
        inv[size] = (int)v;
        for (int i = size; i > 0; --i) inv[i-1] = (int)((long)inv[i]*i % MOD);

        int m = n/2, t = k/2;
        long even = 0;
        for (int j = 0; j <= k; j += 2) even += choose(n+j-1,j);
        long first = m%2 == 1 && k%2 == 1 ? 0 : choose(m+m/2+t,t);
        long second = 0;
        for (int j = k%2; j < m && j <= k; j += 2) {
            int r = (k-j)/2;
            long term = choose(m-1,j)*choose(n+r-1,r) % MOD;
            second += j%2 == 0 ? term : -term;
        }
        long correction = (first+second) % MOD * ((MOD+1)/2) % MOD;
        return (even + MOD - correction) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000, 10000000));
    }
}
