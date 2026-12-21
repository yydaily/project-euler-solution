class Solver {
    static final long MASK = (1L << 26)-1;

    static long closest(long[] a, long[] buf, int l, int r) {
        if (r-l < 2) return 1L << 60;
        int m = (l+r)/2;
        long center = a[m] >> 26;
        long best = closest(a,buf,l,m);
        best = Math.min(best, closest(a,buf,m,r));

        // Merge by y, then reuse the buffer for the central strip.
        int i = l, j = m;
        for (int k = l; k < r; ++k) {
            if (j == r || (i < m && (a[i]&MASK) <= (a[j]&MASK))) buf[k] = a[i++];
            else buf[k] = a[j++];
        }
        for (int k = l; k < r; ++k) a[k] = buf[k];
        int size = 0;
        for (int k = l; k < r; ++k) {
            long x = a[k] >> 26, y = a[k]&MASK;
            if ((x-center)*(x-center) >= best) continue;
            for (int t = size-1; t >= 0; --t) {
                long dy = y-(buf[t]&MASK);
                if (dy*dy >= best) break;
                long dx = x-(buf[t] >> 26);
                best = Math.min(best, dx*dx+dy*dy);
            }
            buf[size++] = a[k];
        }
        return best;
    }

    static double solve(int n) {
        long[] a = new long[n], buf = new long[n];
        long s = 290797;
        for (int i = 0; i < n; ++i) {
            long x = s;
            s = s*s%50515093;
            a[i] = (x << 26) | s;
            s = s*s%50515093;
        }
        java.util.Arrays.sort(a);
        return Math.sqrt(closest(a,buf,0,n));
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.9f%n", solve(2000000));
    }
}
