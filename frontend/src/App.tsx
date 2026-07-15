// import { Navigate, Route, BrowserRouter as Router, Routes } from 'react-router-dom';
// import { AuthProvider } from './hooks/useAuth';
// import LandingPage from './pages/LandingPage';
// import { LoginPage } from './components/auth/LoginPage';
// import { ProtectedRoute } from './components/common/ProtectedRoute';
// import { Layout } from './components/common/Layout';
// import { HomePage } from './components/dashboard/HomePage';
// import { GISDashboard } from './components/dashboard/GISDashboard';
// import CustomerDashboard from "./pages/customer/CustomerDashboard";
// import PoliciesPage from "./pages/customer/PoliciesPage";
// import ClaimsPage from "./pages/customer/ClaimsPage";
// import ClaimDetailsPage from "./pages/customer/ClaimDetailsPage";
// import CreateClaimPage from "./pages/customer/CreateClaimPage";
// import NotificationPage from "./pages/customer/NotificationPage";
// import ProfilePage from "./pages/customer/ProfilePage";
// import CustomerLayout from "./components/customer/CustomerLayout";
// import ReportsPage from "./pages/customer/ReportsPage";
// import PolicyDetailsPage from "./pages/customer/PolicyDetailsPage";

// // Underwriter imports
// import UnderwriterLayout from "./components/underwriter/UnderwriterLayout";
// import UnderwriterDashboard from "./pages/underwriter/UnderwriterDashboard";
// import PolicyManagementPage from "./pages/underwriter/PolicyManagementPage";
// import CreatePolicyPage from "./pages/underwriter/CreatePolicyPage";
// import EditPolicyPage from "./pages/underwriter/EditPolicyPage";
// import ClaimReviewPage from "./pages/underwriter/ClaimReviewPage";

// function App() {
//   return (
//     <AuthProvider>
//       <Router>
//         <Routes>
//           <Route path="/" element={<LandingPage />} />
//           <Route path="/login/:role" element={<LoginPage />} />
//           <Route path="/login" element={<LoginPage />} />
          
//           {/* Admin / General Portal (old dashboard) */}
//           <Route
//             element={
//               <ProtectedRoute>
//                 <Layout />
//               </ProtectedRoute>
//             }
//           >
//             <Route path="dashboard" element={<HomePage />} />
//             <Route path="dashboard/gis" element={<GISDashboard />} />

//             {/* Customer Portal */}
//             <Route
//               path="customer"
//               element={<CustomerLayout />}
//             >
//               <Route
//                 path="dashboard"
//                 element={<CustomerDashboard />}
//               />
//               <Route
//                 path="policies"
//                 element={<PoliciesPage />}
//               />
//               <Route
//                 path="claims"
//                 element={<ClaimsPage />}
//               />
//               <Route
//                 path="claims/new"
//                 element={<CreateClaimPage />}
//               />
//               <Route
//                 path="claims/:id"
//                 element={<ClaimDetailsPage />}
//               />
//               <Route
//                 path="reports"
//                 element={<ReportsPage />}
//               />
//               <Route
//                 path="policies/:id"
//                 element={<PolicyDetailsPage />}
//               />
//               <Route
//                 path="notifications"
//                 element={<NotificationPage />}
//               />
//               <Route
//                 path="profile"
//                 element={<ProfilePage />}
//               />
//             </Route>
//           </Route>

//           {/* Underwriter Portal */}
//           <Route
//             path="/underwriter"
//             element={
//               <ProtectedRoute>
//                 <UnderwriterLayout />
//               </ProtectedRoute>
//             }
//           >
//             <Route index element={<Navigate to="/underwriter/dashboard" replace />} />
//             <Route path="dashboard" element={<UnderwriterDashboard />} />
//             <Route path="policies" element={<PolicyManagementPage />} />
//             <Route path="policies/create" element={<CreatePolicyPage />} />
//             <Route path="policies/edit/:id" element={<EditPolicyPage />} />
//             <Route path="claims" element={<ClaimReviewPage />} />
//           </Route>

//           <Route path="*" element={<Navigate to="/dashboard" replace />} />
//         </Routes>
//       </Router>
//     </AuthProvider>
//   );
// }

// export default App;

import { BrowserRouter as Router, Routes, Route, Navigate } from "react-router-dom";
import { AuthProvider } from "./hooks/useAuth";
import { ProtectedRoute } from "./components/common/ProtectedRoute";

import LandingPage from "./pages/LandingPage";
import { LoginPage } from "./components/auth/LoginPage";

/* Admin */
import { Layout } from "./components/common/Layout";
import { HomePage } from "./components/dashboard/HomePage";
import { GISDashboard } from "./components/dashboard/GISDashboard";

/* Customer */
import CustomerLayout from "./components/customer/CustomerLayout";
import CustomerDashboard from "./pages/customer/CustomerDashboard";
import PoliciesPage from "./pages/customer/PoliciesPage";
import ClaimsPage from "./pages/customer/ClaimsPage";
import ClaimDetailsPage from "./pages/customer/ClaimDetailsPage";
import CreateClaimPage from "./pages/customer/CreateClaimPage";
import NotificationPage from "./pages/customer/NotificationPage";
import ProfilePage from "./pages/customer/ProfilePage";
import ReportsPage from "./pages/customer/ReportsPage";
import PolicyDetailsPage from "./pages/customer/PolicyDetailsPage";
import { ReportMap } from "./pages/ReportMap";

/* Underwriter */
import UnderwriterLayout from "./components/underwriter/UnderwriterLayout";
import UnderwriterDashboard from "./pages/underwriter/UnderwriterDashboard";
import PolicyManagementPage from "./pages/underwriter/PolicyManagementPage";
import CreatePolicyPage from "./pages/underwriter/CreatePolicyPage";
import EditPolicyPage from "./pages/underwriter/EditPolicyPage";
import ClaimReviewPage from "./pages/underwriter/ClaimReviewPage";

function App() {
  return (
    <AuthProvider>
      <Router>
        <Routes>

          <Route path="/" element={<LandingPage />} />
          <Route path="/login" element={<LoginPage />} />
          <Route path="/login/:role" element={<LoginPage />} />

          {/* ---------------- ADMIN ---------------- */}

          <Route
            path="/dashboard"
            element={
              <ProtectedRoute>
                <Layout />
              </ProtectedRoute>
            }
          >
<Route index element={<HomePage />} />
<Route path="gis" element={<GISDashboard />} />
<Route path="report-map" element={<ReportMap />} />
          </Route>

          {/* ---------------- CUSTOMER ---------------- */}

          <Route
            path="/customer"
            element={
              <ProtectedRoute>
                <CustomerLayout />
              </ProtectedRoute>
            }
          >
            <Route index element={<Navigate to="dashboard" replace />} />

            <Route path="dashboard" element={<CustomerDashboard />} />

            <Route path="policies" element={<PoliciesPage />} />
            <Route path="policies/:id" element={<PolicyDetailsPage />} />

            <Route path="claims" element={<ClaimsPage />} />
            <Route path="claims/new" element={<CreateClaimPage />} />
            <Route path="claims/:id" element={<ClaimDetailsPage />} />

            <Route path="reports" element={<ReportsPage />} />
            <Route path="notifications" element={<NotificationPage />} />
            <Route path="profile" element={<ProfilePage />} />
          </Route>

          {/* ---------------- UNDERWRITER ---------------- */}

          <Route
            path="/underwriter"
            element={
              <ProtectedRoute>
                <UnderwriterLayout />
              </ProtectedRoute>
            }
          >
            <Route index element={<Navigate to="dashboard" replace />} />

            <Route path="dashboard" element={<UnderwriterDashboard />} />

            <Route path="policies" element={<PolicyManagementPage />} />
            <Route path="policies/create" element={<CreatePolicyPage />} />
            <Route path="policies/edit/:id" element={<EditPolicyPage />} />

            <Route path="claims" element={<ClaimReviewPage />} />
          </Route>

          <Route path="*" element={<Navigate to="/" replace />} />

        </Routes>
      </Router>
    </AuthProvider>
  );
}

export default App;