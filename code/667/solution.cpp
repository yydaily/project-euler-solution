#include <iostream>
#include <vector>
#include <iomanip>
#include <functional>
#include <algorithm>
#include <cmath>

double width(double a, double angle) {
    double h = std::sqrt(1-(a-0.5)*(a-0.5)), v = std::sqrt(1-a*a);
    double c = std::cos(angle), s = std::sin(angle);
    double x[] = {-a, -0.5, 0.5, a, 0};
    double y[] = {h, 0, 0, h, h-v};
    double right = -10, top = 10;
    for (int i = 0; i < 5; ++i) {
        double p = x[i], q = y[i];
        x[i] = c*p-s*q;
        y[i] = s*p+c*q;
        right = std::max(right, x[i]);
        top = std::min(top, y[i]);
    }
    double best = 0;
    for (int i = 0; i < 5; ++i) {
        int j = (i+1)%5;
        double u = right-x[i], w = y[i]-top;
        double p = right-x[j], q = y[j]-top;
        best = std::max(best, std::min(u, w));
        if ((u-w)*(p-q) < 0)
            best = std::max(best, (u*q-w*p)/(u-w-p+q));
    }
    return best;
}

double maximize(const std::function<double(double)>& f,
                       double lo, double hi, int parts) {
    double step = (hi-lo)/parts, best = 0;
    std::vector<double> values(parts+1);
    for (int i = 0; i <= parts; ++i) {
        values[i] = f(lo+i*step);
        best = std::max(best, values[i]);
    }
    for (int i = 1; i < parts; ++i) {
        if (values[i] < std::max(values[i-1], values[i+1])) continue;
        double a = lo+(i-1)*step, b = lo+(i+1)*step;
        double r = (std::sqrt(5.0)-1)/2;
        double u = b-r*(b-a), v = a+r*(b-a);
        double fu = f(u), fv = f(v);
        for (int j = 0; j < 64; ++j) {
            if (fu < fv) {
                a = u;
                u = v;
                fu = fv;
                v = a+r*(b-a);
                fv = f(v);
            } else {
                b = v;
                v = u;
                fv = fu;
                u = b-r*(b-a);
                fu = f(u);
            }
        }
        best = std::max(best, f((a+b)/2));
    }
    return best;
}

double area(double a) {
    double h = std::sqrt(1-(a-0.5)*(a-0.5)), v = std::sqrt(1-a*a);
    double w = maximize([a](double t){ return width(a, t); },
                        0, std::acos(-1.0)/4, 90);
    w = std::max(w, h);
    return ((a+0.5)*h-a*v)/(w*w);
}

double solve() {
    return maximize(area, 0.75, 1, 100);
}

int main() {
    std::cout << std::fixed << std::setprecision(10) << solve() << '\n';
}
