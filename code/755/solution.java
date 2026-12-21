class Solver {
    static long solve(long n) {
        java.util.ArrayList<Long> fib = new java.util.ArrayList<>();
        fib.add(1L); fib.add(2L);
        while (fib.get(fib.size()-1) <= n) {
            int k = fib.size();
            fib.add(fib.get(k-1) + fib.get(k-2));
        }

        java.util.HashMap<Long, Long> memo = new java.util.HashMap<>();
        class Counter {
            long count(long x) {
                if (x <= 0) return x == 0 ? 1 : 0;
                if (memo.containsKey(x)) return memo.get(x);
                int i = 0;
                while (fib.get(i+1) <= x) ++i;
                long result = (1L << i) + count(x - fib.get(i))
                            - count(fib.get(i+1) - 3 - x);
                memo.put(x, result);
                return result;
            }
        }
        return new Counter().count(n);
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000L));
    }
}
