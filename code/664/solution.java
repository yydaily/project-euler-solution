class Solver {
    static int solve(int n) {
        double pi = Math.PI;
        double h = Math.log((1+Math.sqrt(5.0))/2);
        // Logarithm of the integral, with the leading Stirling approximation.
        double value = (n+0.5)*Math.log(n)-n+0.5*Math.log(2*pi)-(n+1)*Math.log(h);
        double error = 2*h/Math.sqrt(2*pi*n);
        // The lower bound also pays for rounding each column down.
        double low = 4+(value+Math.log(1-2*error))/h;
        double high = 4+(value+1.0/(12*n)+Math.log(1+error))/h;
        if ((int)low != (int)high) throw new ArithmeticException();
        return (int)low;
    }

    public static void main(String[] args) {
        System.out.println(solve(1234567));
    }
}
