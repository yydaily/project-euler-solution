class Solver {
    static final long mod = 989898989;

    static long triangle(long n) {
        return n > 0 ? n*(n+1)/2 : 0;
    }

    static long solve(int m) {
        long[] powers = new long[m+1], zero = new long[m+2], one = new long[m+2];
        powers[0] = 1;
        for (int i = 1; i <= m; ++i) powers[i] = 2*powers[i-1] % mod;
        long total = triangle(m-1);
        for (int len = 1; len < m; ++len)
            total = (total + powers[len]*triangle(m-len-1)) % mod;

        zero[0] = one[0] = 1;
        for (int s = 1; s < m-1; ++s) {
            int carry = 1 - s%2, target = (s+1-3*carry)/2;
            long ways = carry == 1 ? one[target] : zero[target];
            long weight = 0;
            for (int d = 1; d < m-s; ++d) {
                long r = m-s-d-1;
                long count = 2*triangle(r+1-carry) + (r+1)*(r+1) - triangle(r-d+carry);
                weight = (weight + powers[d-1]*count) % mod;
            }
            total = (total + weight*ways) % mod;
            // Record the outgoing carry before processing the next column.
            for (int i = s; i >= 0; --i) {
                long a = zero[i], b = i == 0 ? 0 : one[i-1];
                zero[i] = (3*a + b) % mod;
                one[i] = (a + 3*b) % mod;
            }
        }
        return 6*total % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(9898));
    }
}
