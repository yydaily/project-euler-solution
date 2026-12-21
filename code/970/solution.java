class Solver {
    // Each constant is rounded to 24 places and split at 12. See constants.py.
    static double difference(long n, long a, long b, long m, long c, long d) {
        return (n*a-m*c)*1e-12 + (n*b-m*d)*1e-24;
    }

    static String solve() {
        long n = 1000000;
        double x = -2.088843015613044, y = 7.461489285654254;
        long k = (long)(-n*x/Math.log(10.0))-1;
        long m = Math.round(n*y/(2*Math.acos(-1.0)));
        double real = difference(k, 2302585092994L, 45684017991L,
                                 n, 2088843015613L, 43855957087L);
        double phase = difference(n, 7461489285654L, 254556906117L,
                                  m, 6283185307179L, 586476925287L);
        double f = 2.0/3 + 2*Math.exp(real)*(x*Math.cos(phase)+y*Math.sin(phase))/(x*x+y*y);
        String answer = "";
        while (answer.length() < 8) {
            f *= 10;
            int digit = (int)f;
            f -= digit;
            if (digit != 6) answer += digit;
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
