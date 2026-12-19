class Solver {
    static double squares(double n) {
        return n*(n+1)*(2*n+1)/6;
    }

    static double solve(long limit) {
        double n = limit, m = (limit+1)/2;
        double h = 0;
        if (limit < 10000) {
            for (long k = (limit+1)/2+1; k <= limit; k++) h += 1.0/k;
        } else {
            // Difference H(n)-H(m), with error O(m^-4).
            h = Math.log(n/m)+(1/n-1/m)/2+(1/(m*m)-1/(n*n))/12;
        }
        double linear = (n-m)*(n+m+1)/2;
        return (squares(m)-m)/6 + 5*(squares(n)-squares(m))/6
             - (2*n+1)*linear + (9*n*(n+1)+1)*(n-m)/6 - squares(n)*h;
    }

    public static void main(String[] args) {
        String s = String.format(java.util.Locale.ROOT, "%.9e", solve(100000000000L));
        System.out.println(s.replace("e+", "e"));
    }
}
