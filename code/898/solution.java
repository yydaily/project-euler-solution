import java.util.ArrayList;

class Solver {
    static class State {
        double score, heads, tails;

        State(double s, double x, double y) {
            score = s;
            heads = x;
            tails = y;
        }
    }

    static ArrayList<State> left = new ArrayList<>();
    static double[] prefix, suffix;

    static double visit(int p, int end, double score, double x, double y) {
        if (p < end) {
            double a = p/100.0, b = (100-p)/100.0, step = Math.log(b/a);
            return visit(p+1, end, score+step, x*b*b, y*a*a)
                 + visit(p+1, end, score-step, x*a*a, y*b*b)
                 + visit(p+1, end, score, x*2*a*b, y*2*a*b);
        }
        if (end == 37) {
            if (score < 0) left.add(new State(score, x, y));
            return 0;
        }
        if (score < 0) return 0;
        int lo = 0, hi = left.size();
        while (lo < hi) {
            int mid = (lo+hi)/2;
            if (left.get(mid).score < -score) lo = mid+1;
            else hi = mid;
        }
        return (score == 0 ? 1 : 2) * (x*suffix[lo] + y*prefix[lo]);
    }

    static double solve() {
        left.clear();
        visit(25, 37, 0, 1, 1);
        left.sort((a,b) -> Double.compare(a.score, b.score));
        int n = left.size();
        prefix = new double[n+1];
        suffix = new double[n+1];
        for (int i = 0; i < n; ++i) prefix[i+1] = prefix[i] + left.get(i).tails;
        suffix[0] = 1;
        for (int i = 0; i < n; ++i) suffix[i+1] = suffix[i] - left.get(i).heads;
        return visit(37, 50, 0, 1, 1) / 2;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve());
    }
}
