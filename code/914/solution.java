class Solver {
    static long gcd(long a, long b) {
        return b == 0 ? a : gcd(b,a%b);
    }

    static long solve() {
        final long limit = 1999999999999999999L;
        long center = (long)Math.sqrt(limit * ((2-Math.sqrt(2.0))/4));
        long best = 0;
        for (int step : new int[]{-1, 1}) {
            for (long n = center; n > 0 && 2*n*n < limit; n += step) {
                long left = limit - n*n;
                long m = (long)Math.sqrt((double)left);
                while (m*m > left) --m;
                while ((m+1)*(m+1) <= left) ++m;
                if (Math.abs(n-center) > 2 && n*(m+1-n) <= best) break;
                if ((m+n) % 2 == 0) --m;
                while (n*(m-n) > best) {
                    if (gcd(m,n) == 1) {
                        best = n*(m-n);
                        break;
                    }
                    m -= 2;
                }
            }
        }
        return best;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
