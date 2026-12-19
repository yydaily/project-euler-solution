class Solver {
    static final long MASK = (1L << 60)-1;

    static long search(long n, long k, long x, long parent, long low, long high, boolean leftFirst) {
        if (k >= n) return x;
        long even = (3*x+2*parent)&MASK, odd = (2*x+3*parent)&MASK;
        // Reflection reverses the endpoints of the search window.
        for (int i = 0; i < 2; i++) {
            int child = leftFirst ? i : 1-i;
            long y = search(n, 2*k+child, child == 0 ? even : odd, x,
                            MASK-high, MASK-low, !leftFirst);
            high = Math.min(high, MASK-y);
            if (high <= low) break;
        }
        return high;
    }

    public static void main(String[] args) {
        System.out.println(search(1000000000000L, 1, 1, 0, 0, MASK, false));
    }
}
