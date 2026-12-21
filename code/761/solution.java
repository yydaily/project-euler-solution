class Solver {
    static double speed(int n) {
        double a = Math.PI / n;
        double t = Math.tan(a);
        int k = 1;
        while (Math.sin((k+1)*a) < (n+k+1)*t*Math.cos((k+1)*a)) ++k;
        double b = (n+k)*t;
        double c = 1 - b/Math.tan(k*a);
        double u = (b + Math.sqrt(b*b - 4*c)) / 2;
        return Math.sqrt(1 + u*u);
    }

    public static void main(String[] args) {
        System.out.printf("%.8f%n", speed(6));
    }
}
