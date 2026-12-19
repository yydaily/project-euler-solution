class Solver {
    static double asinhPositive(double t) {
        return Math.log(t+Math.sqrt(1+t*t));
    }

    static double integral(double a, double b) {
        double x = a*a, y = b*b, r = Math.sqrt(x+y);
        double v = a*x*x+b*y*y+r*(3*x*y-x*x-y*y);
        return (v+2.5*(a*y*y*asinhPositive(a/b)+b*x*x*asinhPositive(b/a)))/15;
    }

    static double rect(double[][] p, int a, int b, int w, int h) {
        return p[a+w][b+h]-p[a+w][b]-p[a][b+h]+p[a][b];
    }

    static double solve(int n) {
        double[][] p = new double[n+1][n+1];
        for (int i = 1; i <= n; ++i)
            for (int j = 1; j <= n; ++j)
                p[i][j] = integral(i,j)+p[i-1][j]+p[i][j-1]-p[i-1][j-1];

        double full = integral(n,n), total = 0;
        for (int x = 1; x < n-1; x++) {
            for (int y = 1; y < n-1; y++) {
                int w = n-x-1, h = n-y-1;
                // Sum outer-hole integrals over all positions by corner symmetry.
                double cross = rect(p,x,y,w,h)-rect(p,x,0,w,h)
                             - rect(p,0,y,w,h)+rect(p,0,0,w,h);
                double area = n*n-x*y;
                total += (w*h*(full+integral(x,y))-2*cross)/(area*area);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.4f%n", solve(40));
    }
}
