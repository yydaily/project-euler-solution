class Solver {
    static final long MOD = 1000000007;

    static long power(long x, long e, long p) {
        long y = 1;
        for (; e > 0; e /= 2) {
            if (e % 2 == 1) y = y*x % p;
            x = x*x % p;
        }
        return y;
    }

    static void transform(long[] a, long p, boolean inverse) {
        int n = a.length;
        for (int i = 1, j = 0; i < n; ++i) {
            int bit = n/2;
            while ((j & bit) != 0) {
                j ^= bit;
                bit /= 2;
            }
            j ^= bit;
            if (i < j) {
                long tmp = a[i];
                a[i] = a[j];
                a[j] = tmp;
            }
        }
        for (int h = 1; h < n; h *= 2) {
            long e = (p-1)/(2*h);
            long root = power(3, inverse ? p-1-e : e, p);
            for (int i = 0; i < n; i += 2*h) {
                long w = 1;
                for (int j = i; j < i+h; ++j) {
                    long x = a[j], y = a[j+h]*w % p;
                    a[j] = (x+y) % p;
                    a[j+h] = (x-y+p) % p;
                    w = w*root % p;
                }
            }
        }
    }

    static long solve(int k, long n) {
        int size = 1;
        while (size <= 2*k) size *= 2;
        long[] fact = new long[k+1], inv = new long[k+1];
        fact[0] = 1;
        for (int i = 1; i <= k; ++i) fact[i] = fact[i-1]*i % MOD;
        inv[k] = power(fact[k], MOD-2, MOD);
        for (int i = k; i > 0; --i) inv[i-1] = inv[i]*i % MOD;

        // Recover coefficients one mixed-radix digit at a time.
        long[] value = new long[k+1], lower = new long[k+1];
        long base = 1;
        long[] primes = {998244353, 1004535809, 469762049};
        for (long p : primes) {
            long[] a = new long[size];
            for (int i = 0; i <= k; ++i) a[i] = power(inv[i], 16, MOD) % p;
            transform(a, p, false);
            long norm = power(size, p-2, p);
            for (int i = 0; i < size; ++i) a[i] = a[i]*a[i] % p * norm % p;
            transform(a, p, true);
            long recip = power(base % p, p-2, p);
            for (int i = 0; i <= k; ++i) {
                long digit = (a[i] - lower[i]%p + p) % p * recip % p;
                value[i] = (value[i] + digit*(base%MOD)) % MOD;
                if (p != primes[2]) lower[i] += digit*base;
            }
            if (p != primes[2]) base *= p;
        }
        long mu = (power(2, n/k, MOD)-2+MOD) % MOD;
        long total = 0;
        for (int i = 0; i <= k; ++i) {
            long choose = fact[k]*inv[i] % MOD * inv[k-i] % MOD;
            long ways = value[i]*power(fact[i], 16, MOD) % MOD;
            total = (total*mu + choose*ways) % MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000, 10000000000000000L));
    }
}
