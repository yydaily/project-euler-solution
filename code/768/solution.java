class Solver {
    static long[] multiply(long[] a, long[] b) {
        int n = a.length;
        long[] c = new long[n];
        for (int i = 0; i < n; ++i)
            for (int j = 0; i+j < n; ++j) c[i+j] += a[i]*b[j];
        return c;
    }

    static long solve(int n, int m) {
        int[] x = {1,0,-1,-1,0,1};
        int[] y = {0,1,1,0,-1,-1};
        long[][] groups = new long[25][m+1];
        for (int mask = 0; mask < 64; ++mask) {
            int u = 0, v = 0, count = 0;
            for (int i = 0; i < 6; ++i) {
                if ((mask >> i & 1) == 0) continue;
                u += x[i];
                v += y[i];
                ++count;
            }
            if (count <= m) ++groups[(u+2)*5+v+2][count];
        }
        int size = 6;
        long[] block = groups[12];
        if (n % 5 == 0) {
            size = 30;
            block = new long[m+1];
            for (long[] poly : groups) {
                long[] square = multiply(poly, poly);
                long[] fifth = multiply(multiply(square, square), poly);
                for (int j = 0; j <= m; ++j) block[j] += fifth[j];
            }
        }
        long[] result = new long[m+1];
        result[0] = 1;
        for (int i = 0; i < n/size; ++i) result = multiply(result, block);
        return result[m];
    }

    public static void main(String[] args) {
        System.out.println(solve(360, 20));
    }
}
