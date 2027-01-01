class Solver {
    static final int P = 10000019;
    static final long MOD = 1L*P*P;
    static long[] fac = new long[P];
    static int[] h = new int[P];

    static long mul(long a, long b) {
        long x = a%P, y = b%P;
        return (x*y + (a/P*y + b/P*x)%P*P)%MOD;
    }

    static void tables() {
        fac[0] = 1;
        for (int i = 1; i < P; ++i) fac[i] = mul(fac[i-1], i);
        // Reflected factorials give both H[i] and H[P-1-i].
        long wilson = (fac[P-1]+1)/P;
        for (int i = 1; i <= (P-1)/2; ++i) {
            long pair = mul(fac[i], fac[P-1-i]);
            if (i%2 == 1) pair = MOD-pair;
            h[i] = h[P-1-i] = (int)((wilson + P - (pair+1)/P) % P);
        }
    }

    static long choose(long n, long k) {
        if (k < 0 || k > n) return 0;
        long r = n-k, value = 1, correction = 0, carries = 0;
        long wilson = (fac[P-1]+1)/P;
        while (n > 0) {
            int a = (int)(n%P), b = (int)(k%P), c = (int)(r%P);
            n /= P;
            k /= P;
            r /= P;
            carries += n-k-r;
            if (carries >= 2) return 0;
            value = mul(value, mul(fac[a], mul(fac[P-1-b],fac[P-1-c])));
            if ((b+c)%2 == 1) value = MOD-value;
            correction += n%P*h[a] - (k%P+1)*h[b] - (r%P+1)*h[c] + 2*wilson;
        }
        if (carries == 1) return (P-value%P)*P;
        return mul(value, 1+(correction%P+P)%P*P);
    }

    static long solve(long n, long k) {
        tables();
        long total = 0;
        for (long j = 0; j <= k/n; ++j) {
            long m = n*(n-2*j), t = k-n*j;
            long coeff = choose(m-t,t)+choose(m-t-1,t-1);
            long term = mul(choose(n,j), coeff%MOD);
            total = (total + (n*j%2 == 1 ? MOD-term : term))%MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000, 1000000000000000L));
    }
}
