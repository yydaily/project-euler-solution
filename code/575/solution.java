class Solver {
    static double solve(int n) {
        double weight = 0;
        for (int k = 1; k <= n; ++k) {
            int r = (k*k-1)/n, c = (k*k-1)%n;
            weight += 4;
            if (r == 0 || r == n-1) --weight;
            if (c == 0 || c == n-1) --weight;
        }
        double degree = 4.0*n*(n-1);
        return ((weight+n)/(degree+n*n) + weight/degree)/2;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.12f%n", solve(1000));
    }
}
