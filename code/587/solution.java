class Solver {
    static double ratio(int n) {
        double y = 1/(n+1+Math.sqrt(2.0*n));
        double t = 1-n*y;
        return (y+t-Math.asin(t))/(2-Math.PI/2);
    }

    static int solve(double target) {
        int lo = 0, hi = 1;
        while (ratio(hi) >= target) hi *= 2;
        while (hi-lo > 1) {
            int mid = lo+(hi-lo)/2;
            if (ratio(mid) < target) hi = mid;
            else lo = mid;
        }
        return hi;
    }

    public static void main(String[] args) {
        System.out.println(solve(0.001));
    }
}
