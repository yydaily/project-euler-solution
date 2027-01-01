class Solver {
    static final long mod = 1001961001;
    static final long inv4 = 751470751, inv30 = 968562301, inv24 = 960212626;

    static long cubes(long t) {
        long u = t*(t+1) % mod;
        return u*u % mod * inv4 % mod;
    }

    static long fourths(long t) {
        long u = t*(t+1) % mod;
        return u*(2*t+1) % mod * (3*u-1) % mod * inv30 % mod;
    }

    static long sevenths(long t) {
        long u = t*(t+1) % mod, square = u*u % mod;
        return square * ((3*square-4*u+2) % mod) % mod * inv24 % mod;
    }

    static long solve(int n) {
        int split = 1;
        while ((long)split*split*split < n) ++split;
        int bound = n / split;
        long[] prefix = new long[bound+1], large = new long[split];
        for (int d = 1; d <= bound; ++d) prefix[d] = d;
        for (int p = 2; p <= bound; ++p) {
            if (prefix[p] != p) continue;
            for (int d = p; d <= bound; d += p) prefix[d] -= prefix[d]/p;
        }
        for (int d = 1; d <= bound; ++d) {
            int weight = d%2 == 1 ? 1 : (d%4 == 0 ? 16 : 0);
            long term = prefix[d]*d % mod * d % mod * d % mod;
            prefix[d] = (prefix[d-1] + weight*term) % mod;
        }

        // large[k] stores the same prefix at floor(n/k).
        for (int k = split-1; k >= 1; --k) {
            int x = n/k;
            long value = (fourths(x) - 8*fourths(x/2)) % mod;
            long coeff = 31*64;
            for (int y = x/4; y > 0; y /= 2) {
                value = (value + coeff*fourths(y)) % mod;
                coeff = coeff*8 % mod;
            }
            long prev = 1;
            for (int left = 2; left <= x; ) {
                int q = x/left, right = x/q;
                long power = cubes(right);
                long subtotal = q <= bound ? prefix[q] : large[k*left];
                value = (value - (power-prev)*subtotal) % mod;
                left = right+1;
                prev = power;
            }
            large[k] = value;
        }

        long total = 0, prev = 0;
        for (int left = 1; left <= n; ) {
            int q = n/left, right = n/q;
            long power = sevenths(right);
            long subtotal = q <= bound ? prefix[q] : large[left];
            total = (total + (power-prev)*subtotal) % mod;
            left = right+1;
            prev = power;
        }
        return (total+mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(12345678));
    }
}
