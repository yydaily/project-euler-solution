#include <iostream>
#include <cmath>
#include <algorithm>
#include <iomanip>
using namespace std;
const double PI = acos(-1.0);

double clipped(double t, double d, double length, double r2) {
    if (r2 <= d*d) return 0;
    double half = sqrt(r2-d*d);
    return max(0.0, min(length, t+half) - max(0.0, t-half)) / length;
}

double correction(double t, double d, double length, double r2) {
    double half = sqrt(max(0.0, r2-d*d));
    double lo = max(-t, -half), hi = min(length-t, half);
    if (lo >= hi) return 0;
    double angle = atan2(hi, d) - atan2(lo, d);
    return (d*(hi-lo) - r2*angle)/2;
}

double gap = 0;
int countAll=0;
double area(double a, double b, double c) {
    double u = (b*b+c*c-a*a)/(2*c), v = c-u;
    double h = sqrt(b*b-u*u), r2 = c*h/(2*PI);
    double bottom = 0, top = h, x = 0, y = 0;
    for (int j = 0; j < 49; ++j) {
        y = (bottom+top)/2;
        double lo = 0, hi = c, left = 0, right = 0;
        for (int i = 0; i < 49; ++i) {
            x = (lo+hi)/2;
            left = clipped((u*x+h*y)/b, (h*x-u*y)/b, b, r2);
            right = clipped((v*(c-x)+h*y)/a, (h*(c-x)-v*y)/a, a, r2);
            if (left > right || (left == right && x < u)) lo = x;
            else hi = x;
        }
        if (c*clipped(x, y, c, r2) > u*left + v*right) bottom = y;
        else top = y;
    }
    double l = clipped((u*x+h*y)/b, (h*x-u*y)/b, b, r2);
    double r = clipped((v*(c-x)+h*y)/a, (h*(c-x)-v*y)/a, a, r2);
    double g = c*abs(h*(l-r))+h*abs(c*clipped(x,y,c,r2)-u*l-v*r);

    ++countAll;
    if (x*h<=y*u || (c-x)*h<=v*y || y<=0) abort();
    double val = c*h/2 + correction(x, y, c, r2)
         + correction((u*x+h*y)/b, (h*x-u*y)/b, b, r2)
         + correction((v*(c-x)+h*y)/a, (h*(c-x)-v*y)/a, a, r2);
    gap += g + g*g/(4*val);
    return val;
}

double solve(int limit) {
    double total = 0;
    for (int a = 1; 3*a <= limit; ++a)
        for (int b = a; a+2*b <= limit; ++b)
            for (int c = b; c < a+b && a+b+c <= limit; ++c)
                total += area(a, b, c);
    return total;
}

int main() {
    std::cout << std::fixed << std::setprecision(12) << solve(200) << ' ' << gap << ' ' << countAll << '\n';
}
