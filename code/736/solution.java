class Solver {
    static long search(long x, long y, int r, int s) {
        if (x == y) return r + s == 0 ? x : 0;
        if (((x + r) << s) < (y << r) + s || ((y + s) << r) < (x << s) + r)
            return 0;
        if (r > 0) {
            long result = search(x + 1, 2 * y, r - 1, s);
            if (result != 0) return result;
        }
        return s > 0 ? search(2 * x, y + 1, r, s - 1) : 0;
    }

    static long solve() {
        // Equal counts are necessary at the lengths searched here.
        for (int k = 46; k <= 55; ++k) {
            long result = search(45, 90, k, k);
            if (result != 0) return result;
        }
        return 0;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
