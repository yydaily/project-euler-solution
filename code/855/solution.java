import java.util.Locale;
class Solver {
    static String solve(int a, int b) {
        double area = 1;
        for (int k = 1; k <= a*b; ++k) {
            area *= (double)(1+(k-1)%a)/k;
            area *= (double)(1+(k-1)%b)/k;
        }
        return String.format(Locale.ROOT, "%.10e", area);
    }

    public static void main(String[] args) {
        System.out.println(solve(5, 8));
    }
}
