class Solver {
    static final long MASK = (1L << 60)-1;

    static long search(long n, long k, long x, long parent, long low, long high, boolean leftFirst) {
        if (k >= n) return x;
        long even = (3*x+2*parent)&MASK, odd = (2*x+3*parent)&MASK;
        // Evaluate one or two complete levels directly.
        if (2*k >= n) return MASK-Math.max(even, odd);
        if (2*k+1 < n && 4*k >= n) {
            long left = Math.max((3*even+2*x)&MASK, (2*even+3*x)&MASK);
            long right = Math.max((3*odd+2*x)&MASK, (2*odd+3*x)&MASK);
            return Math.min(left, right);
        }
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
