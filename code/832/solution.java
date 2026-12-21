class Solver {
    static final long mod = 1000000007;

    static long solve(long n) {
        long total = 0;
        for (long size = 1; n > 0; size *= 4) {
            long k = n < size ? n : size;
            for (long place = 1; place <= size; place *= 4) {
                long count = k;
                if (place < size) {
                    long period = 4*place;
                    long tail = k % period;
                    count -= k/period*place + (tail < place ? tail : place);
                }
                total = (total + 6*(place % mod)*(count % mod)) % mod;
            }
            n -= k;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
