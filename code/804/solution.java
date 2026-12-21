class Solver {
    static long root(long n) {
        long r = (long)Math.sqrt(n);
        if (r*r > n) --r;
        if ((r+1)*(r+1) <= n) ++r;
        return r;
    }

    static long solve(long n) {
        long total = 2*root(n);
        for (long y = 1; 163*y*y <= 4*n; ++y) {
            long r = root(4*n-163*y*y);
            total += 2*(r+1-(r+y)%2);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
