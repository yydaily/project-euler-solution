class Solver {
    static long inverse(long a, long mod) {
        long b = mod, x = 1, y = 0;
        while (b != 0) {
            long r = a%b, t = x-a/b*y;
            a = b;
            b = r;
            x = y;
            y = t;
        }
        return x < 0 ? x+mod : x;
    }

    static long mul(long a, long b, long mod) {
        long result = 0;
        while (b > 0) {
            if ((b&1) != 0) result = (result+a)%mod;
            a = (a+a)%mod;
            b >>= 1;
        }
        return result;
    }

    // For p=137 all denominators 1,...,8 are units modulo p^k.
    static long solve() {
        final int p = 137, digits = 8;
        long mod = 1;
        for (int i = 0; i < digits; ++i) mod *= p;
        long[] v = new long[digits+1], delta = new long[digits+1];
        for (int i = 0; i < digits; ++i) {
            v[i+1] = v[i];
            for (int j = 1; j < p; j++) v[i+1] = (v[i+1]+inverse(i*p+j, mod))%mod;
        }
        for (int i = 0; i <= digits; ++i) {
            delta[i] = v[0];
            for (int j = 0; j < digits-i; j++) v[j] = (v[j+1]+mod-v[j])%mod;
        }

        java.util.List<long[]> nodes = java.util.List.of(new long[]{0,0});
        while (mod > 1) {
            java.util.List<long[]> children = new java.util.ArrayList<>();
            long last = 0;
            for (long[] node : nodes) {
                long n = node[0], s = node[1]/p;
                long choose = 1;
                for (int i = 1; i <= digits && i <= n; i++) {
                    choose = mul(mul(choose, n-i+1, mod), inverse(i, mod), mod);
                    s = (s+mul(choose, delta[i], mod))%mod;
                }
                for (int j = 0; j < p; ++j) {
                    last = n*p+j;
                    if (j > 0) s = (s+inverse(last, mod))%mod;
                    if (last > 0 && s%p == 0)
                        children.add(new long[]{last, s});
                }
            }
            if (children.isEmpty()) return last;
            nodes = children;
            mod /= p;
        }
        throw new IllegalStateException("insufficient precision");
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
