class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static double expected(int n) {
        int size = n+1;
        double[] empty = new double[size*size+1], span = new double[size+1];
        empty[0] = 1;
        for (int i = 1; i <= size*size; ++i) empty[i] = empty[i-1]*n/size;
        for (int k = 2; k <= size; ++k)
            for (int j = 1; j < k; ++j)
                span[k] += (1-empty[j])*(1-empty[k-j]);

        double area = 0;
        int[] counts = new int[2*n*n+1];
        for (int u = 1; u <= n; ++u) {
            for (int v = 0; v <= n; ++v) {
                if (gcd(u,v) != 1) continue;
                // Bin grid points by their line parallel to (u,v).
                for (int y = 0; y <= n; ++y)
                    for (int x = 0; x <= n; ++x)
                        ++counts[u*y + v*(n-x)];
                int below = 0;
                for (int i = 0; i <= (u+v)*n; ++i) {
                    int k = counts[i];
                    if (k >= 2) area += ((u+v)*n-2*i)*empty[below]*span[k];
                    below += k;
                    counts[i] = 0;
                }
            }
        }
        return area;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.5f%n", expected(100));
    }
}
