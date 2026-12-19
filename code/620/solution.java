class Solver {
    static long solve(int n) {
        final double pi = Math.PI;
        long total = 0;
        for (int s = 5; s <= n-11; ++s)
            for (int p = 5; 2*p < n-s; ++p) {
                int b = s+p;
                for (int q = p+1; q <= n-s-p; ++q) {
                    int a = s+q;
                    double d = p+q-2*pi;
                    double delta = a*a-b*b;
                    double alpha = Math.acos((delta+d*d)/(2*a*d));
                    double gamma = Math.acos((delta-d*d)/(2*b*d));
                    total += (int)((a*alpha+b*gamma)/pi);
                }
            }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(500));
    }
}
