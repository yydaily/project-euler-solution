class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static double distance(double a, double b, double c) {
        double product = a * b * c;
        double h = product * (a + b + c);
        double u = a * b + b * c + c * a;
        double radius = product / (u + 2 * Math.sqrt(h));
        return radius * Math.sqrt((u * u - 3 * h) / h);
    }

    static double solve(int limit) {
        double total = 0;
        int count = 0;
        for (int a = 1; a < limit - 1; ++a) {
            for (int b = a + 1; b < limit; ++b) {
                long g = gcd(a, b);
                for (int c = b + 1; c <= limit; ++c) {
                    if (gcd(g, c) != 1) continue;
                    total += distance(a, b, c);
                    ++count;
                }
            }
        }
        return total / count;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve(100));
    }
}
