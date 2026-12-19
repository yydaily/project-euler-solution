class Solver {
    static long unrestricted(long n) {
        long total = 0;
        for (long y = 2; y*y <= n; y++) {
            long limit = n/y, end = Math.min(2*y-1, limit);
            for (long x = y+1; x <= end; ) {
                // All x in this interval allow the same range of scale factors.
                long q = limit/x, last = Math.min(end, limit/q);
                long sum = (x+last)*(last-x+1)/2;
                total += y*sum*(q*(q+1)/2);
                x = last+1;
            }
        }
        return total;
    }

    static long solve(int n) {
        int limit = (int)Math.sqrt(n/6);
        int[] mu = new int[limit+1];
        mu[1] = 1;
        long total = 0;
        for (int d = 1; d <= limit; d++) {
            if (mu[d] == 0) continue;
            for (int j = 2*d; j <= limit; j += d) mu[j] -= mu[d];
            total += mu[d]*d*d*unrestricted(n/(d*d));
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000));
    }
}
