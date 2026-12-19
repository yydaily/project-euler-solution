class Solver {
    static long solve(int n) {
        int[] mu = new int[n+1];
        mu[1] = 1;
        long total = 0;
        for (int d = 1; d <= n/2; d++) {
            if (mu[d] == 0) continue;
            for (int j = 2*d; j <= n; j += d) mu[j] -= mu[d];
            int limit = n/d, bound = 3*limit/2;
            long ways = 0;
            for (int q = 2; q*q <= bound; q++) {
                for (int p = 1; p < q; p++) {
                    int step = (d&1) != 0 && ((p|q)&1) != 0 ? 2 : 1;
                    int stride = (d&1) != 0 && ((p+q)&1) != 0 ? 2 : 1;
                    for (int r = stride; r <= bound/q; r += stride) {
                        int end = (limit+p*r)/q;
                        // The first denominator is the smaller one (including ties).
                        int lo = Math.max(q,(q*r+p-1)/p);
                        lo = Math.max(lo,((3*p-q)*r+q-p-1)/(q-p));
                        lo += (r-lo)&(step-1);
                        if (lo <= end) ways += (end-lo)/step+1;
                        // Swapped denominators flip the side difference.
                        lo = Math.max(q+1,((3*p+q)*r+q+p-1)/(q+p));
                        lo += (r-lo)&(step-1);
                        int hi = Math.min(end,q*r/p);
                        if (lo <= hi) ways += (hi-lo)/step+1;
                    }
                }
            }
            total += mu[d]*ways;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
