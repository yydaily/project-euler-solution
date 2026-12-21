class Solver {
    static long turns(long x, long y) {
        int a = 0, b = 1, c = 2;
        long elapsed = 0;
        while (x != y) {
            if (x < y) {
                long t = x;
                x = y;
                y = t;
                int id = a;
                a = b;
                b = id;
            }
            long q = (x-1)/y;
            x -= q*y;
            elapsed += 3*(q/2);
            if (q % 2 != 0) {
                elapsed += (c-a+3) % 3;
                int id = c;
                c = a;
                a = id;
            }
        }
        return elapsed + c + 1;
    }

    static long power(int a, int b) {
        long result = 1;
        for (int i = 0; i < b; ++i) result *= a;
        return result;
    }

    static long solve() {
        long total = 0;
        for (int a = 1; a <= 7; ++a)
            for (int b = 1; b <= 19; ++b)
                total += turns(power(a,b), power(b,a));
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
