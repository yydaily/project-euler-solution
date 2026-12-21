#include <iostream>
#include <algorithm>
#include <iomanip>
constexpr int n = 101;
struct Chains {
    double left[n], right[n];
};

double root(double z, double target) {
    double y = 1.5;
    for (int i = 0; i < 10; ++i)
        y -= ((y+z)*(y*y+z*z)-target) / ((y+z)*(y+z)+2*y*y);
    return y;
}

Chains chains(double r) {
    Chains data;
    data.left[0] = r;
    data.left[1] = root(-1, 4*r*r*r);
    data.right[0] = 1;
    data.right[1] = root(-r, 4);
    for (int k = 2; k < n; ++k) {
        for (double* v : {data.left, data.right})
            v[k] = v[k-1] * root(v[k-2]/v[k-1], 4);
    }
    return data;
}

double search(double a, double b, const Chains& low, const Chains& high) {
    double scale = high.left[1] / low.left[1];
    double mid = (a+b)/2, best = 0;
    for (int i = 1; i < n-1; ++i) {
        int j = n-2-i;
        if (high.left[i]/scale > high.right[j]+1e-10 ||
            low.left[i]*scale < low.right[j]-1e-10) continue;
        Chains data = chains(mid);
        if (b-a > 1e-10)
            return std::max(search(a,mid,low,data), search(mid,b,data,high));
        double x[n];
        for (int k = 0; k <= i; ++k) x[i-k] = -data.left[k]/data.left[i];
        for (int k = 0; k <= j; ++k) x[i+1+k] = data.right[k]/data.right[j];
        double area = 2;
        for (int k = 1; k < n; ++k) {
            double u = x[k-1], v = x[k];
            area -= (v-u)*(u*u*u*u+v*v*v*v)/2;
        }
        best = std::max(best, area);
    }
    return best;
}

double solve() {
    return search(0, 1, chains(0), chains(1));
}

int main() {
    std::cout << std::fixed << std::setprecision(9) << solve() << '\n';
}
