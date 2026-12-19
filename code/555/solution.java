class Solver {
    static long squares(long n) {
        return n*(n+1)*(2*n+1)/6;
    }

    static long solve(long p, long m) {
        long total = 0;
        for (long lo = 1; lo <= p/2; ) {
            // All d=k-s in this interval admit the same number of multiples.
            long q = p/lo, hi = p/q, count = q-1;
            long linear = (lo+hi)*(hi-lo+1)/2;
            long quadratic = squares(hi)-squares(lo-1);
            total += count*((2*m+1)*linear-count*quadratic);
            lo = hi+1;
        }
        return total/2;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000, 1000000));
    }
}
