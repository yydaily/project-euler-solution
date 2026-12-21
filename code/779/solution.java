class Solver {
    static double solve(int limit) {
        boolean[] composite = new boolean[limit+1];
        for (int p = 2; p*p <= limit; ++p)
            if (!composite[p])
                for (int j = p*p; j <= limit; j += p) composite[j] = true;

        double weight = 1, total = 0, error = 0;
        for (int p = 2; p <= limit; ++p) {
            if (composite[p]) continue;
            double term = weight/p/(p-1)/(p-1);
            double y = term - error;
            double next = total + y;
            error = (next-total) - y;
            total = next;
            weight -= weight/p;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf("%.12f%n", solve(2000000));
    }
}
