class Solver {
    static int solve(int rank) {
        // Fractional logarithms relative to log10(1.23), scaled by 10^18.
        final long width = 3516573722837138L;
        final long up = 1879150140314262L, down = 2331253109434583L;
        int j = 90;
        long x = 2794498318909637L;
        for (int i = 1; i < rank; ++i) {
            if (x+up < width) {
                j += 196;
                x += up;
            } else if (x >= down) {
                j += 289;
                x -= down;
            } else {
                j += 485;
                x += up-down;
            }
        }
        return j;
    }

    public static void main(String[] args) {
        System.out.println(solve(678910));
    }
}
