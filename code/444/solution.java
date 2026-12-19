import java.util.Locale;

class Solver {
    public static void main(String[] args) {
        int k = 20;
        double n = 1e14;
        double gamma = 0.57721566490153286;
        double h = Math.log(n + k) + gamma + 0.5 / (n + k);
        double choose = 1;
        for (int i = 1; i <= k; i++) {
            choose *= (n + i) / i;
            h -= 1.0 / i;
        }
        System.out.println(String.format(Locale.ROOT, "%.9e", choose * h).replace("e+", "e"));
    }
}
