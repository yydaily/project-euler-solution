import java.util.Locale;
class Solver {
    static double area(int p, int q) {
        double t = Math.acos(-1.0)/p;
        double scale = 2*Math.sin(t)*Math.sin(t);
        double sum = q%2 == 1 ? Math.tan(t) : 0, error = 0;
        for (int k = q; k >= 2; k -= 2) {
            double term = scale*Math.tan((k-1)*t)/(Math.cos(k*t)*Math.cos((k-2)*t));
            double y = term-error, next = sum+y;
            error = (next-sum)-y;
            sum = next;
        }
        return p*sum;
    }

    static String solve() {
        double total = 0;
        int a = 1, b = 2;
        for (int n = 3; n <= 34; ++n) {
            total += area(a+b, a);
            int next = a+b;
            a = b;
            b = next;
        }
        return String.format(Locale.ROOT, "%.10f", total);
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
