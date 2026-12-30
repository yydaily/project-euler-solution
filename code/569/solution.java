class Solver {
    static boolean flatter(long dx, long dy, long width, long rise) {
        if (dx <= 100000000000L && width <= 100000000000L)
            return dx*rise > width*dy;
        if (dx/dy != width/rise) return dx/dy > width/rise;
        return (dx%dy)*rise > (width%rise)*dy;
    }

    static int solve(int n) {
        final int limit = 90000000;
        boolean[] composite = new boolean[limit/2];
        for (int p = 3; p*p < limit; p += 2)
            if (!composite[p/2])
                for (int j = p*p/2; j < limit/2; j += p) composite[j] = true;

        long[] x = new long[n];
        int[] y = new int[n];
        // Put the first summit at the origin.
        int down = 0, peaks = 1;
        for (int p = 3; p < limit && peaks < n; p += 2) {
            if (composite[p/2]) continue;
            if (down == 0) {
                down = p;
            } else {
                x[peaks] = x[peaks-1] + down + p;
                y[peaks] = y[peaks-1] - down + p;
                ++peaks;
                down = 0;
            }
        }
        if (peaks != n) throw new IllegalArgumentException("sieve limit");

        int[] start = new int[n+1], visible = new int[8*n];
        int size = 0;
        for (int i = 1; i < n; ++i) {
            int j = i-1;
            // The first entry of every nonempty list is implicit.
            while (j > 0) {
                long width = x[i] - x[j], rise = y[i] - y[j];
                if (flatter(x[j]-x[j-1], y[j]-y[j-1], width, rise)) {
                    --j;
                } else {
                    int lo = start[j], hi = start[j+1];
                    while (lo < hi) {
                        int mid = (lo + hi)/2, k = visible[mid];
                        if (flatter(x[j]-x[k], y[j]-y[k], width, rise)) hi = mid;
                        else lo = mid+1;
                    }
                    if (lo == start[j+1]) break;
                    j = visible[lo];
                }
                if (size == visible.length) visible = java.util.Arrays.copyOf(visible, 2*size);
                visible[size++] = j;
            }
            start[i+1] = size;
        }
        return size + n - 1;
    }

    public static void main(String[] args) {
        System.out.println(solve(2500000));
    }
}
