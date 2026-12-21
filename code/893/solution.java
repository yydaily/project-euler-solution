class Solver {
    static int solve(int n) {
        int digits[] = {6,2,5,5,4,5,6,3,7,6};
        int[] product = new int[n+1];
        for (int i = 1; i <= n; ++i)
            product[i] = product[i/10] + digits[i%10];
        for (int i = 2; i <= n/2; ++i)
            for (int j = 2; j <= i && j <= n/i; ++j)
                product[i*j] = Math.min(product[i*j], product[i]+product[j]+2);

        int largest = 0;
        for (int c : product) largest = Math.max(largest, c);
        int[] order = new int[n], best = new int[n+1];
        int length = 0;
        for (int c = 2; 2*c+2 < largest; ++c)
            for (int i = 1; i <= n; ++i)
                if (product[i] == c) order[length++] = i;

        int total = 0;
        for (int i = 1; i <= n; ++i) {
            int value = product[i];
            for (int k = 0; k < length; ++k) {
                int a = order[k], cost = product[a];
                if (2*cost+2 >= value) break;
                if (a < i) value = Math.min(value, cost+2+best[i-a]);
            }
            best[i] = value;
            total += value;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
