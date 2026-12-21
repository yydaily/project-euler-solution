class Solver {
    static final long P = 1000000007;

    static long power(long a, long e) {
        long v = 1;
        while (e > 0) {
            if (e%2 == 1) v = v*a%P;
            a = a*a%P;
            e /= 2;
        }
        return v;
    }

    // Compute floor(m*m/P) without forming m*m.
    static long quotient(long m) {
        long q = m/P, r = m%P;
        return q*(m+r) + r*r/P;
    }

    static long first(long target) {
        long lo = 0, hi = 16*P;
        while (lo < hi) {
            long mid = (lo+hi)/2;
            if (quotient(mid) < target) lo = mid+1;
            else hi = mid;
        }
        return lo;
    }

    static long solve(int limit) {
        boolean[] pending = new boolean[limit+1];
        long total = 0;
        int left = 0;
        for (int d = 1; d <= limit; ++d) {
            long r = power(P-d, (P+1)/4);
            if (r*r%P == P-d) total += Math.min(r, P-r);
            else {
                pending[d] = true;
                ++left;
            }
        }
        for (int k = 1; k <= 256 && left > 0; ++k) {
            long end = first(k*P);
            for (long m = first(k*P-limit); m < end; ++m) {
                int d = (int)(k*P-quotient(m));
                if (pending[d]) {
                    pending[d] = false;
                    --left;
                    total += m;
                }
            }
        }
        if (left != 0) throw new IllegalStateException("Search bound exhausted");
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
