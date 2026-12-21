#include <iostream>
#include <cmath>
#include <iomanip>
double decay(double h) {
    double lo = 0, hi = 1;
    for (int i = 0; i < 60; ++i) {
        double t = (lo+hi)/2;
        if (cosh(7*t/2)*cos(h/2) < -cos(7*h/2)*cosh(t/2)) lo = t;
        else hi = t;
    }
    return (lo+hi)/2;
}

double sector(double a, double b, double c) {
    return a*a*asin(sqrt(b*c/((a+b)*(a+c))));
}

double gap(double a, double b, double c) {
    return sqrt(a*b*c*(a+b+c)) - sector(a,b,c) - sector(b,c,a) - sector(c,a,b);
}

double solve() {
    double pi = acos(-1), lo = pi/4, hi = 4*pi/15;
    for (int i = 0; i < 60; ++i) {
        double h = (lo+hi)/2, t = decay(h);
        if (cosh(4*t)*cos(7*h/2) > cosh(7*t/2)*cos(4*h)) lo = h;
        else hi = h;
    }
    double q = exp(-decay((lo+hi)/2));
    return (gap(1,q,pow(q,8)) + gap(1,pow(q,7),pow(q,8))) / (1-q*q);
}

int main() {
    std::cout << std::fixed << std::setprecision(10) << solve() << '\n';
}
