class Solver {
    static final long MOD = 1000000007;

    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }

    static long power(long a, long e, long mod) {
        long r = 1;
        for (; e > 0; e /= 2) {
            if (e%2 == 1) r = r*a%mod;
            a = a*a%mod;
        }
        return r;
    }

    static long order(long m) {
        long rest = m, period = m;
        for (long p = 2; rest > 1; ++p) {
            if (p*p > rest) p = rest;
            if (rest%p != 0) continue;
            period -= period/p;
            while (rest%p == 0) rest /= p;
        }
        rest = period;
        for (long p = 2; rest > 1; ++p) {
            if (p*p > rest) p = rest;
            if (rest%p != 0) continue;
            while (rest%p == 0) rest /= p;
            while (period%p == 0 && power(10, period/p, m) == 1) period /= p;
        }
        return period;
    }

    static long smallest(long a, long b) {
        long den = 10*b-a;
        if (den <= 0) return 0;
        long minLen = 1;
        for (long scale = 1; a*scale < b; scale *= 10) ++minLen;
        long best = MOD, digit = 0;
        for (long d = 1; d <= 9; ++d) {
            if (den%d != 0) continue;
            long m = den/d;
            if (gcd(m, 10) != 1) continue;
            long step = order(m);
            long len = (minLen+step-1)/step*step;
            if (len >= best) continue;
            // Above 10^8 the upper digit test only needs the sign.
            long scale = 1;
            for (long j = 1; j < len && j <= 8; ++j) scale *= 10;
            if (((d+1)*a-10*b)*scale >= d*b) continue;
            best = len;
            digit = d;
        }
        if (digit == 0) return 0;
        return digit*b*(power(10,best,MOD)-1)%MOD*power(den,MOD-2,MOD)%MOD;
    }

    static long solve(int limit) {
        long total = 0;
        for (int u = 1; u <= limit; ++u) {
            for (int v = 1; v <= limit; ++v) {
                if (gcd(u,v) == 1) total += smallest(u*u*u,v*v*v);
            }
        }
        return total%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(200));
    }
}
